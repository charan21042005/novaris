<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 🧪 NOVARIS Airflow DAG Tests (`/services/mlops/airflow/tests`)
### Topological Proof, Offline Honesty & Live `DagBag` Verification (`Day 65+`)

<p align="center">
  <img src="https://img.shields.io/badge/Pytest-27%2F27_Specs_PASSED-00E676?style=flat-square&logo=pytest&logoColor=white" alt="27/27 Pytest" />
  <img src="https://img.shields.io/badge/DagBag-0_Import_Errors-017CEE?style=flat-square&logo=apacheairflow&logoColor=white" alt="0 Import Errors" />
</p>

---

</div>

## 📂 Test Suites

| File | Coverage Scope | Link |
| :--- | :--- | :---: |
| **`test_day65_airflow_dags.py`** | Verifies Day 65 Kahn topological cycle rejection, default retry/catchup settings, real repo contract detection, honest offline HTTP probes, atomic JSON deduplication, & live Apache Airflow `DagBag` task edges | [`test_day65_airflow_dags.py`](./test_day65_airflow_dags.py) |
| **`test_day66_retraining_dags.py`** | Verifies Day 66 6-stage retraining DAG acyclicity, `resolve_fraud_ml_python`, real 48-row `verified_fraud_reviews.jsonl` counts, insufficient-label gate blocking, atomic topology sealing & live `DagBag` check | [`test_day66_retraining_dags.py`](./test_day66_retraining_dags.py) |
| **`test_day67_mlflow_dags.py`** | Verifies Day 67 4-stage MLflow Registry DAG acyclicity, `>= 2` comparable versions gate, atomic report merge & live Apache Airflow `DagBag` zero-error import | [`test_day67_mlflow_dags.py`](./test_day67_mlflow_dags.py) |
| **`test_day68_drift_dags.py`** | Verifies Day 68 4-stage Evidently Drift Monitor DAG acyclicity, generated HTML + feature depth gate, atomic topology merge & live Apache Airflow `DagBag` import | [`test_day68_drift_dags.py`](./test_day68_drift_dags.py) |
| **`test_day69_integration_dags.py`** | Verifies Day 69 5-stage E2E Integration DAG acyclicity, SHA-256 live scoring transition gate, rollback/restore gate & live `DagBag` zero-error import | [`test_day69_integration_dags.py`](./test_day69_integration_dags.py) |

---

<div align="center">

<!-- Bottom Banner -->
<p align="center">
  <img src="../../../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

<p align="center">
  <strong>NOVARIS Airflow Test Harness • Maintained by <a href="https://github.com/charan21042005">Tokachichu Sri Charan</a></strong>
</p>

</div>
