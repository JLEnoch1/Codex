# EXP-001 交付包

结论：固定场景通过。先阅读[实验验收报告](EXP-001-report.md)。

## 入口

- [实验验收报告](EXP-001-report.md)：结论、路径、资源、反证条件和 Gate 更新。
- [HTML 修复报告](report/EXP-001-report.html)：研发可直接离线打开。
- [JSON 修复报告](report/EXP-001-report.json)：确定性结构化报告。
- [身份与授权记录](identity/identity-and-authorization.md)：源码、APK、签名与授权边界。
- [决策记录](decision-log.md)：候选技术为何通过、限制和失效条件。
- [实验清单](experiment-manifest.json)：所有固定输入和摘要。

## 目录

- `fixtures/`：正例、负例 APK，源码 ZIP 和 Git bundle。
- `identity/`：公钥证书、签名验证结果、授权记录。
- `config/`：Source/Sink 规则和网络拒绝策略。
- `normalized/`：Finding Core、Taint Path、网络绑定、负例与运行摘要。
- `evidence/`：DEX、Jimple 与 JADX 视图。
- `raw/flowdroid/`：六轮正式运行的原始日志、XML、状态与遥测。
- `raw/calibration/`：参数校准中暴露失败语义的原始日志。
- `build/`：Fixture 构建脚本与正式运行脚本。

私钥、真实凭据、真实业务端点和第三方 APK 均不在交付包中。

`build/run-formal.sh` 是交付版重放脚本。运行前需把
`FLOWDROID_JAR` 指向 SHA-256 为
`51dadead47a173c494c2fa4855b1e8bd3b54e702a2c4b5ed58e60153009ae218`
的 FlowDroid 2.15.1 fat JAR；脚本还会校验 Android platform JAR，并从
FlowDroid JAR 临时解出随发行包提供的方法摘要。
