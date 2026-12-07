# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 4: FRAUD AI ENGINE (Phase 4, Day 45: Redis Online Feature Store Bridge)
# FILE: services/fraud-ml/app/feature_store.py
# PURPOSE: Wire Feature Engineering Directly to Phase 2 Redis Velocity & Entity Keys
# ==============================================================================
#
# 📚 COMPUTER SCIENCE & DISTRIBUTED FEATURE STORE ARCHITECTURE FOR BEGINNERS:
#
# 1. CROSS-LANGUAGE CONTRACT: HOW GO (PHASE 2) AND PYTHON (PHASE 4) SHARE REDIS:
#    In Phase 2 (Day 20 & Day 25), NOVARIS's Go Gateway & Enrichment workers
#    wrote real-time streaming signals into Redis (`localhost:6379`) using fixed,
#    documented key layouts (`services/gateway/internal/redis/velocity.go` &
#    `services/gateway/internal/enrichment/store.go`):
#      - Sorted Set `novaris:velocity:<payer_id>` -> ZSET(score=epoch_ms, member="<tx>:<cents>:<ns>")
#      - JSON Profile `novaris:entity:payer:<payer_id>` -> {"avg_amount_24h_cents": "...", ...}
#      - JSON Profile `novaris:entity:device:<device_id>` -> {"trust_score": "...", ...}
#      - Geo Anchor   `novaris:geo:payer:<payer_id>` -> {"lat": ..., "lon": ..., "ts_ms": ...}
#    Python does NOT maintain a separate siloed database! `NovarisOnlineFeatureStore`
#    speaks the EXACT same binary/JSON key conventions so real traffic ingested by
#    Go is immediately queryable in microseconds by Python ML!
#
# 2. WHY BOTH `LiveRedisBackend` AND `InMemoryRedisBackend` EXIST (`ADR-0008`):
#    - **Live Mode (`LiveRedisBackend`):** Connects via `redis-py` connection pool
#      with tight socket timeouts (`<= 10ms`) to live Redis 7 (`localhost:6379`).
#    - **Hermetic Test Mode (`InMemoryRedisBackend`):** Mirrors Go Day 19's
#      `MockClient` — including a virtual controllable clock (`advance_ms(...)`) so
#      unit tests verify 5-minute Sorted Set sliding-window eviction in < 1ms without
#      sleeping 300 real seconds or requiring Docker Desktop running in CI!
#
# 3. THE FINTECH SURVIVABILITY INVARIANT (GRACEFUL DEGRADATION):
#    If Redis crashes or experiences a packet-loss timeout (`> 10ms`), this module
#    NEVER throws an unhandled `500` error that blocks customer checkouts! Instead,
#    `get_online_features()` catches the storage error and emits a conservative
#    baseline vector stamped `fallback_used=True`, matching Go `defaultFallbackVector()`.
# ==============================================================================

from __future__ import annotations

from dataclasses import dataclass
import json
import threading
import time
from typing import Any, Callable, Dict, List, Mapping, Optional, Protocol, Tuple

import redis

from app.config import Settings, get_settings
from app.features import (
    GeoHopSignals,
    OnlineFeatureVector,
    compute_geo_hop_signals,
    compute_online_feature_vector,
    format_go_velocity_member,
    parse_go_velocity_member,
)


# ==============================================================================
# 1. ABSTRACT REDIS STORAGE PROTOCOL & HERMETIC / LIVE BACKENDS
# ==============================================================================


class RedisBackend(Protocol):
    """Minimal subset of Redis commands shared cleanly by live & mock backends."""

    backend_name: str

    def now_ms(self) -> int: ...
    def ping(self) -> bool: ...
    def get(self, key: str) -> Optional[str]: ...
    def set(self, key: str, value: str, ex: Optional[int] = None) -> None: ...
    def zadd(self, key: str, mapping: Mapping[str, float]) -> None: ...
    def zremrangebyscore(self, key: str, min_score: str, max_score: str) -> int: ...
    def zrangebyscore(self, key: str, min_score: str, max_score: str) -> List[str]: ...
    def expire(self, key: str, seconds: int) -> bool: ...
    def delete(self, *keys: str) -> int: ...


def _parse_score_bound(bound: str) -> Tuple[float, bool]:
    """Parse Redis score filters such as `'-inf'`, `'+inf'`, `'(1000.0'`, `'1000.0'`.

    Returns `(numeric_value, is_exclusive)` so in-memory ZSET pruning & queries
    behave identically to real Redis C code!
    """
    text = str(bound).strip()
    if text == "-inf":
        return float("-inf"), False
    if text == "+inf":
        return float("inf"), False
    if text.startswith("("):
        return float(text[1:]), True
    return float(text), False


def _score_in_range(score: float, min_val: float, min_excl: bool, max_val: float, max_excl: bool) -> bool:
    above_min = (score > min_val) if min_excl else (score >= min_val)
    below_max = (score < max_val) if max_excl else (score <= max_val)
    return above_min and below_max


class InMemoryRedisBackend:
    """Thread-safe virtual-clock Redis emulator supporting Strings, ZSETs & TTLs.

    Mirrors Go's `services/gateway/internal/redis/mock.go` so sliding-window expiry
    and latency fallback simulations execute deterministically in microseconds.
    """

    backend_name: str = "in-memory"

    def __init__(self, initial_time_ms: Optional[int] = None) -> None:
        self._lock = threading.RLock()
        self._kv: Dict[str, Tuple[str, Optional[int]]] = {}
        self._zsets: Dict[str, Tuple[Dict[str, float], Optional[int]]] = {}
        self._virtual_ms: int = (
            int(initial_time_ms) if initial_time_ms is not None else int(time.time() * 1000)
        )
        self.simulate_failure: Optional[Exception] = None

    def now_ms(self) -> int:
        with self._lock:
            return self._virtual_ms

    def advance_ms(self, delta_ms: int) -> int:
        """Fast-forward virtual clock identically to Go `MockClient.FastForward()`."""
        with self._lock:
            self._virtual_ms += int(delta_ms)
            return self._virtual_ms

    def _check_fault(self) -> None:
        if self.simulate_failure is not None:
            raise self.simulate_failure

    def _evict_if_expired_kv(self, key: str) -> None:
        entry = self._kv.get(key)
        if entry is not None and entry[1] is not None and self._virtual_ms >= entry[1]:
            del self._kv[key]

    def _evict_if_expired_zset(self, key: str) -> None:
        entry = self._zsets.get(key)
        if entry is not None and entry[1] is not None and self._virtual_ms >= entry[1]:
            del self._zsets[key]

    def ping(self) -> bool:
        self._check_fault()
        return True

    def get(self, key: str) -> Optional[str]:
        with self._lock:
            self._check_fault()
            self._evict_if_expired_kv(key)
            entry = self._kv.get(key)
            return entry[0] if entry is not None else None

    def set(self, key: str, value: str, ex: Optional[int] = None) -> None:
        with self._lock:
            self._check_fault()
            expires_at = (self._virtual_ms + int(ex) * 1000) if (ex is not None and ex > 0) else None
            self._kv[key] = (str(value), expires_at)

    def zadd(self, key: str, mapping: Mapping[str, float]) -> None:
        with self._lock:
            self._check_fault()
            self._evict_if_expired_zset(key)
            members, expires_at = self._zsets.get(key, ({}, None))
            for member, score in mapping.items():
                members[str(member)] = float(score)
            self._zsets[key] = (members, expires_at)

    def zremrangebyscore(self, key: str, min_score: str, max_score: str) -> int:
        with self._lock:
            self._check_fault()
            self._evict_if_expired_zset(key)
            entry = self._zsets.get(key)
            if entry is None:
                return 0
            members, expires_at = entry
            min_v, min_e = _parse_score_bound(min_score)
            max_v, max_e = _parse_score_bound(max_score)
            to_remove = [
                m for m, s in members.items() if _score_in_range(s, min_v, min_e, max_v, max_e)
            ]
            for m in to_remove:
                del members[m]
            if not members:
                del self._zsets[key]
            else:
                self._zsets[key] = (members, expires_at)
            return len(to_remove)

    def zrangebyscore(self, key: str, min_score: str, max_score: str) -> List[str]:
        with self._lock:
            self._check_fault()
            self._evict_if_expired_zset(key)
            entry = self._zsets.get(key)
            if entry is None:
                return []
            members, _ = entry
            min_v, min_e = _parse_score_bound(min_score)
            max_v, max_e = _parse_score_bound(max_score)
            matched = [
                (s, m) for m, s in members.items() if _score_in_range(s, min_v, min_e, max_v, max_e)
            ]
            matched.sort(key=lambda pair: (pair[0], pair[1]))
            return [m for _, m in matched]

    def expire(self, key: str, seconds: int) -> bool:
        with self._lock:
            self._check_fault()
            expires_at = self._virtual_ms + int(seconds) * 1000
            if key in self._kv:
                self._kv[key] = (self._kv[key][0], expires_at)
                return True
            if key in self._zsets:
                self._zsets[key] = (self._zsets[key][0], expires_at)
                return True
            return False

    def delete(self, *keys: str) -> int:
        with self._lock:
            self._check_fault()
            removed = 0
            for key in keys:
                if key in self._kv:
                    del self._kv[key]
                    removed += 1
                if key in self._zsets:
                    del self._zsets[key]
                    removed += 1
            return removed


class LiveRedisBackend:
    """Production `redis-py` pooled client bound to strict low-latency SLA timeouts."""

    backend_name: str = "redis-live"

    def __init__(
        self,
        redis_url: str = "redis://localhost:6379/0",
        *,
        socket_timeout_ms: float = 10.0,
    ) -> None:
        timeout_sec = max(0.001, float(socket_timeout_ms) / 1000.0)
        self._client = redis.Redis.from_url(
            redis_url,
            decode_responses=True,
            socket_connect_timeout=timeout_sec,
            socket_timeout=timeout_sec,
            retry_on_timeout=False,
        )

    def now_ms(self) -> int:
        return int(time.time() * 1000)

    def ping(self) -> bool:
        return bool(self._client.ping())

    def get(self, key: str) -> Optional[str]:
        val = self._client.get(key)
        return str(val) if val is not None else None

    def set(self, key: str, value: str, ex: Optional[int] = None) -> None:
        self._client.set(key, value, ex=ex)

    def zadd(self, key: str, mapping: Mapping[str, float]) -> None:
        self._client.zadd(key, mapping)

    def zremrangebyscore(self, key: str, min_score: str, max_score: str) -> int:
        return int(self._client.zremrangebyscore(key, min_score, max_score))

    def zrangebyscore(self, key: str, min_score: str, max_score: str) -> List[str]:
        return [str(m) for m in self._client.zrangebyscore(key, min_score, max_score)]

    def expire(self, key: str, seconds: int) -> bool:
        return bool(self._client.expire(key, seconds))

    def delete(self, *keys: str) -> int:
        if not keys:
            return 0
        return int(self._client.delete(*keys))


def create_redis_backend(
    settings: Optional[Settings] = None,
    *,
    prefer_live: bool = True,
) -> RedisBackend:
    """Try live Redis cleanly first (`prefer_live=True`); fall back to in-memory store if offline."""
    cfg = settings or get_settings()
    if prefer_live:
        try:
            live = LiveRedisBackend(
                redis_url=cfg.redis_url,
                socket_timeout_ms=cfg.redis_socket_timeout_ms,
            )
            if live.ping():
                return live
        except (redis.RedisError, OSError, TimeoutError):
            pass
    return InMemoryRedisBackend()


# ==============================================================================
# 2. NOVARIS ONLINE FEATURE STORE (VELOCITY ZSET + ENTITY PROFILE + GEO-HOP)
# ==============================================================================


@dataclass(frozen=True)
class OnlineEntityKeys:
    """Entity keys matching Go's `enrichment.EntityKeys` (`store.go#L64`)."""

    payer_id: str
    payee_id: str = ""
    device_id: str = ""
    ip_address: str = ""
    merchant_id: str = ""

    def validate(self) -> None:
        if not self.payer_id or not self.payer_id.strip():
            raise ValueError("payer_id cannot be empty")


@dataclass(frozen=True)
class VelocityWindowSummary:
    """5-minute and 1-hour sliding-window counters computed from Redis ZSET."""

    tx_count_5m: int
    volume_cents_5m: int
    max_amount_5m_cents: int
    tx_count_1h: int
    is_velocity_spike: bool


class NovarisOnlineFeatureStore:
    """Python counterpart to Go `RedisOnlineStore` sharing Phase 2 Redis keys."""

    def __init__(
        self,
        backend: Optional[RedisBackend] = None,
        *,
        settings: Optional[Settings] = None,
    ) -> None:
        self._cfg = settings or get_settings()
        self._backend: RedisBackend = backend or InMemoryRedisBackend()
        self._prefix = self._cfg.redis_key_prefix
        self._window_5m_ms = int(self._cfg.velocity_window_seconds) * 1000
        self._window_1h_ms = 3600 * 1000
        self._spike_threshold = int(self._cfg.velocity_spike_threshold)
        self._min_geo_km = float(self._cfg.geo_hop_min_distance_km)
        self._max_geo_kmh = float(self._cfg.geo_hop_max_speed_kmh)

    @property
    def backend(self) -> RedisBackend:
        return self._backend

    def velocity_key(self, payer_id: str) -> str:
        """Return `novaris:velocity:<payer_id>` matching Go `VelocityKeyPrefix`."""
        return f"{self._prefix}velocity:{payer_id.strip()}"

    def entity_key(self, entity_type: str, entity_id: str) -> str:
        """Return `novaris:entity:<type>:<id>` matching Go `store.go#L304`."""
        return f"{self._prefix}entity:{entity_type.strip()}:{entity_id.strip()}"

    def geo_key(self, payer_id: str) -> str:
        """Return `novaris:geo:payer:<payer_id>` tracking previous coordinate anchor."""
        return f"{self._prefix}geo:payer:{payer_id.strip()}"

    def seed_entity_profile(
        self,
        entity_type: str,
        entity_id: str,
        profile: Mapping[str, Any],
        ttl_seconds: int = 86400,
    ) -> None:
        """Write JSON entity baseline profile cleanly with 24h TTL (`store.go#L292`)."""
        stringified = {str(k): str(v) for k, v in profile.items()}
        self._backend.set(
            self.entity_key(entity_type, entity_id),
            json.dumps(stringified, sort_keys=True),
            ex=ttl_seconds,
        )

    def seed_geo_anchor(
        self,
        payer_id: str,
        lat: float,
        lon: float,
        ts_ms: Optional[int] = None,
        ttl_seconds: int = 86400,
    ) -> None:
        """Record the latest verified geographic coordinate + timestamp for geo-hop tracking."""
        anchor_ts = int(ts_ms) if ts_ms is not None else self._backend.now_ms()
        payload = json.dumps({"lat": float(lat), "lon": float(lon), "ts_ms": anchor_ts})
        self._backend.set(self.geo_key(payer_id), payload, ex=ttl_seconds)

    def record_transaction_event(
        self,
        payer_id: str,
        payment_id: str,
        amount_cents: int,
        *,
        ts_ms: Optional[int] = None,
        lat: Optional[float] = None,
        lon: Optional[float] = None,
    ) -> VelocityWindowSummary:
        """Write payment into `novaris:velocity:<payer_id>`, prune `>1h` stale entries & refresh TTL."""
        if not payer_id or not payer_id.strip():
            raise ValueError("payer_id cannot be empty")

        now_ms = int(ts_ms) if ts_ms is not None else self._backend.now_ms()
        key = self.velocity_key(payer_id)
        cutoff_1h_ms = now_ms - self._window_1h_ms

        self._backend.zremrangebyscore(key, "-inf", f"({cutoff_1h_ms}")
        member = format_go_velocity_member(payment_id, amount_cents, now_ms)
        self._backend.zadd(key, {member: float(now_ms)})
        # Keep key alive slightly longer than the 1h max sliding window (`3600s + 60s`)
        self._backend.expire(key, 3660)

        if lat is not None and lon is not None:
            self.seed_geo_anchor(payer_id, lat=lat, lon=lon, ts_ms=now_ms)

        return self.get_velocity_snapshot(payer_id, now_ms=now_ms)

    def get_velocity_snapshot(
        self,
        payer_id: str,
        *,
        now_ms: Optional[int] = None,
    ) -> VelocityWindowSummary:
        """Prune stale ZSET entries and compute 5m + 1h velocity & volume features."""
        ref_ms = int(now_ms) if now_ms is not None else self._backend.now_ms()
        key = self.velocity_key(payer_id)

        cutoff_1h_ms = ref_ms - self._window_1h_ms
        cutoff_5m_ms = ref_ms - self._window_5m_ms

        self._backend.zremrangebyscore(key, "-inf", f"({cutoff_1h_ms}")
        members_1h = self._backend.zrangebyscore(key, str(cutoff_1h_ms), "+inf")
        members_5m = self._backend.zrangebyscore(key, str(cutoff_5m_ms), "+inf")

        volume_5m = 0
        max_5m = 0
        count_5m = 0
        for member in members_5m:
            parsed = parse_go_velocity_member(member)
            if parsed is None:
                continue
            _, amt_cents, _ = parsed
            count_5m += 1
            volume_5m += amt_cents
            if amt_cents > max_5m:
                max_5m = amt_cents

        return VelocityWindowSummary(
            tx_count_5m=count_5m,
            volume_cents_5m=volume_5m,
            max_amount_5m_cents=max_5m,
            tx_count_1h=len(members_1h),
            is_velocity_spike=count_5m >= self._spike_threshold,
        )

    def get_online_features(
        self,
        keys: OnlineEntityKeys,
        amount_cents: int,
        *,
        curr_lat: Optional[float] = None,
        curr_lon: Optional[float] = None,
        now_ms: Optional[int] = None,
    ) -> OnlineFeatureVector:
        """Fetch all online signals from Redis and construct the finalized 12-float ML vector.

        Enforces `ADR-0008` Graceful Degradation: on ANY Redis timeout or connection
        loss, returns a conservative neutral fallback stamped `fallback_used=True`.
        """
        keys.validate()
        start_ns = time.perf_counter_ns()
        ref_ms = int(now_ms) if now_ms is not None else None

        try:
            current_ms = ref_ms if ref_ms is not None else self._backend.now_ms()
            velocity = self.get_velocity_snapshot(keys.payer_id, now_ms=current_ms)

            avg_24h_cents = 10_000
            payer_raw = self._backend.get(self.entity_key("payer", keys.payer_id))
            if payer_raw:
                payer_prof = json.loads(payer_raw)
                raw_avg = payer_prof.get("avg_amount_24h_cents")
                if raw_avg is not None and int(raw_avg) > 0:
                    avg_24h_cents = int(raw_avg)

            device_trust = 0.80
            device_match = True
            if keys.device_id:
                dev_raw = self._backend.get(self.entity_key("device", keys.device_id))
                if dev_raw:
                    dev_prof = json.loads(dev_raw)
                    if "trust_score" in dev_prof:
                        device_trust = float(dev_prof["trust_score"])
                    if "known_payer_id" in dev_prof:
                        device_match = str(dev_prof["known_payer_id"]) == keys.payer_id

            geo_signals = GeoHopSignals(0.0, 0.0, 0.0, 0.0, False)
            if curr_lat is not None and curr_lon is not None:
                geo_raw = self._backend.get(self.geo_key(keys.payer_id))
                if geo_raw:
                    anchor = json.loads(geo_raw)
                    geo_signals = compute_geo_hop_signals(
                        prev_lat=float(anchor["lat"]),
                        prev_lon=float(anchor["lon"]),
                        prev_ts_ms=int(anchor["ts_ms"]),
                        curr_lat=float(curr_lat),
                        curr_lon=float(curr_lon),
                        curr_ts_ms=current_ms,
                        min_distance_km=self._min_geo_km,
                        max_speed_kmh=self._max_geo_kmh,
                    )

            elapsed_us = (time.perf_counter_ns() - start_ns) // 1000
            return compute_online_feature_vector(
                amount_cents=amount_cents,
                tx_count_5m=velocity.tx_count_5m,
                volume_cents_5m=velocity.volume_cents_5m,
                max_amount_5m_cents=velocity.max_amount_5m_cents,
                tx_count_1h=velocity.tx_count_1h,
                avg_amount_24h_cents=avg_24h_cents,
                velocity_spike_threshold=self._spike_threshold,
                device_trust_score=device_trust,
                device_match=device_match,
                geo_signals=geo_signals,
                retrieval_latency_us=elapsed_us,
                fallback_used=False,
                store_backend=self._backend.backend_name,
            )
        except (redis.RedisError, OSError, TimeoutError, json.JSONDecodeError, ValueError):
            # Conservative fallback matching Go `defaultFallbackVector()` (`device_trust = 0.70`)
            elapsed_us = (time.perf_counter_ns() - start_ns) // 1000
            return compute_online_feature_vector(
                amount_cents=amount_cents,
                tx_count_5m=0,
                volume_cents_5m=0,
                max_amount_5m_cents=0,
                tx_count_1h=0,
                avg_amount_24h_cents=10_000,
                velocity_spike_threshold=self._spike_threshold,
                device_trust_score=0.70,
                device_match=True,
                geo_signals=None,
                retrieval_latency_us=elapsed_us,
                fallback_used=True,
                store_backend=f"{self._backend.backend_name}-fallback",
            )
