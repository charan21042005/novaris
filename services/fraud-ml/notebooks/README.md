<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 📓 NOVARIS Fraud AI Notebooks (`/services/fraud-ml/notebooks`)
### Interactive Human-Readable Jupyter Notebooks Accompanying Production Pipeline Modules (Day 44+)

<p align="center">
  <img src="https://img.shields.io/badge/Phase_1_Capstone-COMPLETED_(100%25_Verified)-00C853?style=flat-square&logo=checkbox&logoColor=white" alt="Phase 1 Capstone" />
  <img src="https://img.shields.io/badge/Phase_2_Capstone-COMPLETED_(100%25_Verified)-00E676?style=flat-square&logo=apachekafka&logoColor=white" alt="Phase 2 Capstone" />
  <img src="https://img.shields.io/badge/Phase_3_Capstone-COMPLETED_(10x_Zero_Race)-00E676?style=flat-square&logo=shield&logoColor=white" alt="Phase 3 Capstone" />
  <img src="https://img.shields.io/badge/Phase_4-Day_44_Notebook_Executed-00E5FF?style=flat-square&logo=jupyter&logoColor=white" alt="Day 44 Notebook" />
  <img src="https://img.shields.io/badge/Dataset-Kaggle_creditcard.csv_(284%2C807_Txns)-FF6D00?style=flat-square&logo=kaggle&logoColor=white" alt="Kaggle Dataset" />
</p>

---

</div>

## 📌 Directory Overview

This folder holds clean, plain-Python **Jupyter Notebooks (`.ipynb`)** mirroring our modular production ML pipeline (`../app/`) for step-by-step interactive walkthroughs, beginner exploration, and live visual verification against [`../data/creditcard.csv`](../data/README.md).

### Notebook Index

| Notebook | Curriculum Day | What It Walks Through Step-by-Step | Link |
| :--- | :---: | :--- | :---: |
| **`day44_fraud_eda.ipynb`** | **Day 44** | Clean human-style Python textbook walkthrough (`17` cells / `8` code cells) covering `creditcard.csv` (`284,807` rows), missing/duplicate checks (`1,081` duplicates), `< 1%` class imbalance (`577.9:1`), `Amount`/`Time` skew, parametric vs. rank statistics (`Cohen's d`, `Welch's t`, `Pearson r`, `Spearman rho`, `Single-Feature ROC-AUC`, `Cliff's delta`, `KS`), and the Accuracy Paradox proof (`DummyClassifier` vs. balanced `LogisticRegression`) with executed outputs | [`day44_fraud_eda.ipynb`](./day44_fraud_eda.ipynb) |

```powershell
# Open directly in VS Code or Jupyter / run headless via python inside services/fraud-ml
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"
code .\notebooks\day44_fraud_eda.ipynb
```

---

<div align="center">

<!-- Bottom Banner -->
<p align="center">
  <img src="../../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

<p align="center">
  <strong>NOVARIS Fraud AI Interactive Notebooks • Maintained by <a href="https://github.com/charan21042005">Tokachichu Sri Charan</a></strong>
</p>

</div>
