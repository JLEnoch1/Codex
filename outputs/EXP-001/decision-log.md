# EXP-001 决策记录

## D-EXP001-001：Fixture 边界

状态：Accepted for EXP-001  
决定：只使用本地新建、明确授权、单 DEX、未混淆的正例和负例；域名固定为 `.invalid`。  
理由：隔离核心污点能力，不把真实业务、授权争议或大型 APK 噪声带入最便宜证伪。  
失效条件：源码提交、APK 哈希、签名身份或授权记录任一不可重放。

## D-EXP001-002：FlowDroid/Soot 的地位

状态：Provisional baseline for the fixed slice  
决定：FlowDroid/Soot 2.15.1 通过本固定场景后，只升级为首个垂直切片的暂定基线，不升级为全产品“已采用”。  
证据：正例三轮各 1 条完整路径，负例三轮各 0 条；路径语义和 Finding Core 稳定。  
失效条件：扩大到混淆、Multi-dex、反射、ICC、真实大型 APK 后，按漏洞类别的准确率、稳定性或资源门槛不达标。

## D-EXP001-003：方法摘要属于分析配置

状态：Accepted  
决定：`String.getBytes(Charset)` 的 StubDroid 摘要必须作为版本化、带摘要的分析输入。  
证据：关闭 taint wrapper 时，正例同时发现 Source 与 Sink 但得到 0 条路径；启用随已校验 FlowDroid JAR 提供的摘要后得到完整路径。  
产品含义：不能只记录“FlowDroid 版本”；规则、平台 JAR、调用图参数和方法摘要必须共同进入配置摘要与结果身份。

## D-EXP001-004：JADX 仅负责展示

状态：Accepted  
决定：JADX 1.5.5 生成 Java 风格视图，但 Finding 只依赖 FlowDroid/Soot 路径、DEX 指令锚点和确定性规则。  
证据：每个路径节点已独立绑定 `dexdump` 的精确指令偏移；移除 JADX 不改变 Finding Core。  
失效条件：研发盲测无法借助 JADX/Jimple/DEX 组合在 5 分钟内理解和定位问题。

## D-EXP001-005：零结果不能靠文件缺失判断

状态：Accepted  
决定：引擎适配器必须联合判断进程码、错误日志、明确完成标记和结果工件；成功的 0 结果由归一化层显式表示。  
证据：FlowDroid 2.15.1 对成功 0 结果不生成 XML；部分致命初始化错误仍返回进程码 0。  
产品含义：`missing XML = zero findings` 和 `exit code 0 = success` 均被禁止。

## D-EXP001-006：稳定身份不包含性能遥测

状态：Accepted  
决定：Finding、Evidence 和路径 ID 只使用规范化语义；时间与内存进入独立 Run telemetry。  
证据：三轮路径完全一致，但一轮 FlowDroid XML 的 `MaxMemoryConsumption` 从 100 MB 变为 102 MB，导致原始 XML 哈希变化。  
产品含义：原始工件必须保留，但不能直接作为 Finding Core 稳定 ID 的输入。

## D-EXP001-007：Android 平台版本限制

状态：Accepted with limitation  
决定：本实验使用已安装的 Android 36.1 `android.jar` 分析 targetSdk 35 Fixture，并把平台 JAR SHA-256 写入配置身份。  
理由：目标 API 在该受控 Fixture 中稳定，且路径可回到 DEX；安装精确 Android 35 平台不是本次最便宜证伪的必要条件。  
失效条件：进入更广基准前仍不能按 APK/规则策略固定或选择精确平台；出现 API 语义差异。

## D-EXP001-008：实验隔离不等于生产隔离

状态：Accepted for local experiment only  
决定：正式运行使用 `sandbox-exec` 禁止网络，并通过 `-Xmx8g`、最多 4 个分析线程和 600 秒阶段超时限制资源。  
限制：本机实验没有非特权容器/虚拟机、seccomp、capabilities、只读挂载或硬 CPU quota。  
失效条件：将当前配置宣称为生产级不可信 APK 隔离，或在未冻结生产 Worker 配置前进入多租户部署。
