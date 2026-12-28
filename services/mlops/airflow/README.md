<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# ⚙️ NOVARIS Apache Airflow Core (`/services/mlops/airflow`)
### TaskFlow DAG Definitions & Topological Verification Harness (`Day 65+`)

<p align="center">
  <img src="https://img.shields.io/badge/Airflow-2.10.4_SequentialExecutor-017CEE?style=flat-square&logo=apacheairflow&logoColor=white" alt="Airflow 2.10.4" />
  <img src="https://img.shields.io/badge/DAGs-Acyclic_Kahn_Verified-00E676?style=flat-square&logo=checkmarx&logoColor=white" alt="Acyclic" />
</p>

---

</div>

## 📂 Subfolders Index

| Subfolder | Purpose | Files Inside | Link |
| :--- | :--- | :--- | :---: |
| **`dags/`** | Scheduled TaskFlow Directed Acyclic Graphs & shared DAG utilities | `day65_novaris_heartbeat_dag.py`, `novaris_dag_utils.py` | [`dags/README.md`](./dags/README.md) |
| **`tests/`** | `pytest` cycle detection, XCom receipt, & real Airflow `DagBag` verification specs | `test_day65_airflow_dags.py` | [`tests/README.md`](./tests/README.md) |

---

<div align="center">

<!-- Bottom Banner -->
<p align="center">
  <img src="../../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

<p align="center">
  <strong>NOVARIS Apache Airflow Submodule • Maintained by <a href="https://github.com/charan21042005">Tokachichu Sri Charan</a></strong>
</p>

</div>
