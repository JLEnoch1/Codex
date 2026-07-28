# APK 自动化安全扫描器产品验收与技术选型

版本：1.0  
日期：2026-07-24  
适用对象：产品经理、安全研发、扫描引擎研发、测试与验收人员

---

## 1. 执行结论

本产品的目标是：研发工程师只需上传 APK，即可获得一份能够回答以下三个问题的修复报告。

1. 存在什么问题，为什么有风险；
2. APK 中的什么事实证明问题存在；
3. 研发应修改什么代码，以及如何验证修复有效。

建议采用以下技术结论。

1. **漏洞事实应以 APK 内的 DEX、Manifest、资源和 Native 二进制为准。**
2. **FlowDroid + Soot/Jimple 作为 Java/Kotlin DEX 层 source–sink 数据流的核心引擎。**
3. **JADX 只负责把 Java/Kotlin 编译后的 DEX 转换为研发可读的 Java 风格伪源码，不负责判定漏洞。**
4. **Manifest、资源配置、危险 API 和局部代码模式使用独立的确定性规则引擎，不强行构造 source–sink。**
5. **高风险或静态分析不确定的问题，用 Android 模拟器、Frida、UI 自动化和网络代理做动态确认。**
6. **`.so` 文件使用 Ghidra Headless 做基础分析；Java/Kotlin 与 JNI 的完整跨语言污点分析列为增强能力。**
7. **大模型只用于证据解释、修复建议、第三方库语义辅助和误报辅助研判，不能单独产生漏洞结论。**
8. **任何只展示一段 JADX 代码、但没有 DEX 锚点、规则命中事实或 source–sink 路径的漏洞，验收不通过。**

一句话技术架构：

> 用确定性程序分析生成事实，用反编译代码展示事实，用动态分析提高置信度，用大模型把事实翻译成研发可以执行的修复方案。

---

## 2. 产品范围

### 2.1 输入

必选输入：

- 单个 APK 文件；
- 扫描策略，例如“基础扫描”“深度扫描”；
- 目标 Android API 范围。

推荐的可选输入：

- R8/ProGuard `mapping.txt`，用于还原混淆后的类名与方法名；
- 应用版本、Git 提交号和构建号；
- 业务数据分类，例如手机号、身份证号、订单、金融数据；
- 允许访问的业务域名；
- 第三方 SDK 白名单；
- 上一版本 APK，用于增量扫描和问题对比。

### 2.2 输出

产品至少输出：

- APK 身份信息和扫描完整性；
- 风险摘要；
- 每个漏洞的描述、证明和修复建议；
- 每个结论的证据等级；
- 扫描覆盖范围、失败模块和分析限制；
- 可机读 JSON；
- 面向研发的 HTML/PDF 或 Web 报告。

### 2.3 不应承诺的能力

APK-only 分析不应宣传为：

- 还原 100% 原始 Java/Kotlin 源码；
- 发现 100% 漏洞；
- 证明所有静态路径都可被真实利用；
- 从混淆代码稳定还原业务变量名；
- 在没有源代码和构建系统时自动生成可直接合并的补丁；
- 仅靠大模型保证无误报。

报告必须把“未发现”“未覆盖”和“分析失败”区分开。

---

## 3. 什么才算漏洞证明

### 3.1 核心原则

反编译代码不是漏洞证明本身，而是证据的可读视图。

完整证明应由以下三层组成：

| 层次 | 内容 | 作用 |
|---|---|---|
| 原始事实层 | APK Hash、DEX 方法签名、指令偏移、Manifest 节点、资源路径、ELF 地址 | 保证证据来自被扫描 APK |
| 分析事实层 | 调用边、污点传播边、规则命中条件、缺失的校验或 Sanitizer | 说明引擎如何得到结论 |
| 展示层 | JADX 伪源码、路径图、中文解释 | 帮助研发阅读和修复 |

其中，原始事实层和分析事实层是验收依据；展示层不能脱离前两层独立存在。

### 3.2 证据类型

不同漏洞应使用不同证据模型。

| 漏洞类型 | 必要证明 | 是否必须有 source–sink |
|---|---|---:|
| 敏感信息外传 | 敏感 Source 到外部 Sink 的完整传播路径 | 是 |
| SQL/命令/路径注入 | 不可信 Source 到危险 Sink，且缺少对应 Sanitizer | 是 |
| Intent/IPC 注入 | 外部可控入口、组件可达性、数据到危险操作的路径 | 通常是 |
| 日志泄露 | 敏感数据到日志 API 的路径 | 是 |
| 硬编码密钥 | 常量位置、密钥特征和实际使用上下文 | 否 |
| 导出组件风险 | Manifest 导出事实、权限保护和代码侧授权检查 | 不一定 |
| `debuggable=true` | Manifest 属性及最终合并值 | 否 |
| 明文流量配置 | Network Security Config、Manifest 和网络 API 使用情况 | 不一定 |
| 弱加密算法 | 算法常量、使用 API 和安全上下文 | 不一定 |
| 不安全 WebView 配置 | 配置 API、可加载内容来源和暴露接口 | 视具体漏洞而定 |
| Native 内存安全问题 | ELF 函数、危险调用、数据约束或动态崩溃证据 | 不是 Java source–sink |

因此，产品不能要求每个漏洞都展示一条人为拼接的 source–sink 路径。

### 3.3 证据等级

建议固定使用以下等级。

| 等级 | 名称 | 判定条件 | 对研发的含义 |
|---|---|---|---|
| E4 | 动态确认 | 静态证据完整，并在受控环境中触发了目标行为 | 已确认，应优先修复 |
| E3 | 高置信静态 | 完整可解析路径，Source、Sink、传播节点和约束均满足 | 高概率真实 |
| E2 | 潜在风险 | 局部路径成立，但反射、动态分发、环境条件或 Sanitizer 语义不完整 | 需要人工确认 |
| E1 | 线索 | 危险 API、配置或字符串命中，尚无完整上下文 | 不应作为阻断项 |
| E0 | 未完成 | 解析、调用图、超时或模块分析失败 | 不能得出安全结论 |

静态路径证明的是“在分析模型下存在可达数据流”，不是自动等同于“攻击者已经成功利用”。

---

## 4. Source–Sink 模型

### 4.1 基本定义

- **Source**：敏感数据或不可信数据进入程序分析范围的位置。
- **Sink**：数据到达后可能造成泄露、注入、越权或危险行为的位置。
- **Propagator**：传播污点的方法、赋值、字段、返回值、容器或 IPC 节点。
- **Sanitizer**：针对特定 Sink 类型有效的校验、编码、过滤、加密或授权控制。
- **Declassifier**：经过明确业务策略后允许降低敏感级别的操作。
- **Entry point**：Activity、Service、Receiver、Provider、Application、Callback 等 Android 隐式入口。

### 4.2 Source 必须分类

Source 至少分成两条独立维度。

敏感性来源：

- 设备标识；
- 定位；
- 联系人；
- 短信；
- 账号与身份；
- 剪贴板；
- 相册、录音、摄像头；
- 凭据、Token、Cookie；
- 业务敏感字段。

可信度来源：

- Intent Extra；
- Deep Link 参数；
- Binder/IPC 输入；
- ContentProvider 参数；
- WebView JavaScript Bridge；
- 网络响应；
- 文件、数据库和剪贴板输入；
- 动态加载内容。

同一个 API 在不同规则中可能承担不同角色。例如，Intent 参数是“外部不可信输入”，但不一定是“隐私敏感数据”。

### 4.3 Sink 必须按漏洞类型分类

- 网络发送；
- 日志；
- 外部存储、共享文件；
- IPC/Intent 外发；
- SQL 执行；
- Shell/进程执行；
- 文件系统路径；
- WebView 加载与 JavaScript 执行；
- 反射调用与动态代码加载；
- 不安全反序列化；
- 剪贴板；
- 弱加密、明文持久化；
- Native/JNI 边界。

### 4.4 Sanitizer 不能全局通用

Sanitizer 必须绑定漏洞类型和 Sink。

例如：

- URL 编码不能作为 SQL 注入 Sanitizer；
- Base64 不能作为敏感数据保护；
- 普通哈希不能自动满足密码存储要求；
- HTTPS API 的出现不等于证书校验一定安全；
- 加密函数的出现不等于密钥管理安全；
- 权限声明不等于运行时授权检查正确。

污点状态建议至少包含：

```text
provenance      数据来源
sensitivity     敏感数据类别
trust           可信度
encoding        已执行的编码
validation      已执行的校验
protection      加密或脱敏状态
authorization   权限或身份校验状态
```

### 4.5 一条合格的路径

合格路径示意：

```text
Source
Lcom/example/DeviceInfo;->readId()Ljava/lang/String; @ dex:0x0012
  TelephonyManager.getImei()

Propagation
Lcom/example/Profile;->build()Ljava/lang/String; @ dex:0x0038
  id -> profile.deviceId

Propagation
Lcom/example/UploadTask;->run()V @ dex:0x006a
  profile.deviceId -> requestBody

Sink
Lokhttp3/RequestBody;->create(...) @ dex:0x007f
  requestBody -> https://unknown.example/upload
```

路径还必须说明：

- 调用边属于直接调用、虚调用、Callback、ICC 还是反射推断；
- 是否存在条件分支；
- 是否发现与该 Sink 类型匹配的 Sanitizer；
- 网络域名是否在业务允许列表；
- 路径是静态可达还是动态已触发。

---

## 5. Source–Sink 路径如何生成

推荐的数据处理过程如下。

```mermaid
flowchart LR
    A["APK 与 SHA-256"] --> B["包、签名、Manifest、资源解析"]
    A --> C["DEX 解析"]
    C --> D["Dexpler 转换为 Jimple IR"]
    B --> E["Android 组件与入口模型"]
    D --> F["调用图、CFG、指针/别名分析"]
    E --> F
    F --> G["IFDS/IDE 污点传播"]
    H["版本化 Source/Sink/Sanitizer 与库摘要"] --> G
    G --> I["路径约束、去重与置信度计算"]
    I --> J["DEX 方法签名与指令偏移证据"]
    J --> K["JADX 可读伪源码映射"]
    I --> L["动态验证任务"]
    K --> M["研发修复报告"]
    L --> M
```

### 5.1 DEX 到分析 IR

APK 中的 Java/Kotlin 逻辑最终以 DEX 字节码存在。Soot 的 Dexpler 将 Dalvik 字节码转换为 Jimple 三地址中间表示，程序分析在 Jimple 上执行，而不是在 JADX 输出的伪源码上执行。

这样做的原因：

- 避免把反编译器的结构恢复错误带入漏洞判定；
- Jimple 更适合构建控制流图、调用图和数据流；
- 分析节点可以回指 DEX 方法与指令位置；
- Java 和 Kotlin 编译后的 DEX 可以使用同一分析模型。

### 5.2 Android 入口和生命周期

Android 没有普通 Java 程序唯一的 `main()`。分析器需要模拟：

- Activity 生命周期；
- Service 生命周期；
- BroadcastReceiver；
- ContentProvider；
- Application；
- Fragment；
- Listener、异步 Callback；
- Handler、Thread、Coroutine 等异步关系；
- Manifest 声明与动态注册组件。

FlowDroid 通过合成入口连接生命周期和 Callback。核心设计源于其上下文、流、字段、对象敏感且生命周期感知的污点分析。

### 5.3 调用图和别名分析

引擎需要计算：

- 静态调用；
- 虚方法分派；
- 接口实现；
- Lambda 和匿名类；
- 字段读写；
- 集合与容器；
- 异步任务；
- 部分反射目标；
- Android Framework Callback。

调用图的精度直接影响：

- 漏掉真实边时产生漏报；
- 引入过多虚假边时产生误报和性能问题。

### 5.4 污点求解

FlowDroid 使用跨过程数据流分析求解 source–sink 可达关系。产品需要在其上增加：

- 自有 Source/Sink/Sanitizer 目录；
- 第三方 SDK 方法摘要；
- 业务域名和数据分类；
- ICC 与 Intent 传播；
- Kotlin/Coroutine 常见模式；
- 路径恢复和稳定 ID；
- 路径后过滤；
- 置信度分级；
- 超时与不完整状态。

### 5.5 证据映射

每个分析节点应保存：

```text
dex_file
class_descriptor
method_descriptor
instruction_offset
opcode_or_ir_statement
call_edge_type
taint_kind
source_sink_rule_id
```

随后再用 JADX 把相关方法渲染为可读伪源码。

当 JADX 代码无法可靠映射时：

1. 报告仍保留 DEX 方法签名和偏移；
2. 显示 Smali 或 Jimple 片段作为兜底；
3. 标注“伪源码映射不完整”；
4. 不得删除该限制后仍宣称是原始源码行号。

---

## 6. 分析引擎与技术选型

### 6.1 确定选型

| 层次 | 选型 | 产品责任 | 选型结论 |
|---|---|---|---|
| APK 身份与结构 | Android Build Tools、Apktool、APKiD | Hash、签名、Manifest、资源、加固与异常包识别 | 采用 |
| DEX 中间表示 | Soot/Dexpler/Jimple | 从 DEX 生成可分析 IR | 采用 |
| 核心污点分析 | FlowDroid + 自研扩展 | Source–sink、生命周期、Callback、路径恢复 | 采用 |
| 代码展示 | JADX | 研发可读伪源码、资源展示 | 采用，但不得作为事实源 |
| 规则引擎 | 自研版本化规则 DSL | Manifest、资源、API、常量、局部 CFG 规则 | 采用 |
| 动态分析 | Android Emulator、ADB、Frida、UI 自动化、mitmproxy | Hook、流量、文件、日志和运行时行为确认 | 深度扫描采用 |
| Native 基础分析 | Ghidra Headless、LIEF | ELF、符号、危险函数、反编译与地址锚点 | 增强版采用 |
| 报告解释 | 受约束 LLM + 检索知识库 | 中文描述、修复建议、路径摘要 | 采用，但不得生成新事实 |
| 基线对比 | MobSF | 能力差异和规则回归参考 | 只作基线，不作核心判定 |

### 6.2 选型硬门槛与决策矩阵

核心引擎不是按知名度选择，而是先满足以下硬门槛：

```text
G1 直接分析 APK/DEX，而不是要求原始源码
G2 理解 Android 生命周期、组件和 Callback
G3 支持跨过程 Source–Sink 污点分析
G4 能输出完整路径，并可扩展到 DEX 原始锚点
G5 支持自定义 Source/Sink/Sanitizer 和第三方库摘要
G6 能固定版本、自动运行并进行回归测试
G7 许可证允许目标产品的部署和分发方式
```

候选方案初筛：

| 候选 | G1 | G2 | G3 | G4 | G5 | 结论 |
|---|---:|---:|---:|---:|---:|---|
| FlowDroid + Soot | 通过 | 通过 | 通过 | 部分通过，需补 DEX 证据映射 | 通过 | 核心方案 |
| Amandroid/Argus-SAF | 通过 | 通过 | 通过 | 部分通过 | 通过 | 对比候选，不作为当前主线 |
| MobSF | 通过 | 部分 | 不满足高精度完整路径要求 | 部分 | 部分 | 基础规则与差异基线 |
| JADX + 正则/文本规则 | 表面通过 | 不通过 | 不通过 | 不通过 | 部分 | 仅适合展示和线索规则 |
| CodeQL/Semgrep 扫描反编译代码 | 部分 | 不通过 | 部分 | 不通过 APK 证据闭环 | 通过 | 不作为 APK-only 核心 |
| SootUp 上自研完整分析 | 部分 | 当前不满足稳健要求 | 需要从头建设 | 可建设 | 可建设 | 跟踪，不在首版承担风险 |

最终 PoC 不能只比较“发现漏洞数量”，必须在同一固定样本、同一 Source/Sink 定义和同一资源限制下比较：

- 路径级 Precision、Recall、F1；
- Android 生命周期、Callback、ICC、异步和反射子项；
- 可恢复的路径节点数量；
- DEX 位置可回溯率；
- 单 APK P50/P95 时间和峰值内存；
- 超时率和崩溃率；
- 规则及第三方库摘要的扩展成本；
- 版本活跃度、许可证和供应链风险。

只有通过本报告第 11 节门禁的组合才能进入生产。“输出更多告警”不是入选理由。

### 6.3 为什么不是“JADX + 文本规则”

JADX 官方明确提示不能保证 100% 正确反编译。仅扫描 JADX 文本会受到以下影响：

- 控制流结构恢复错误；
- Kotlin 语法和协程状态机失真；
- 方法内联和匿名类重构；
- 变量名丢失；
- 混淆；
- 反射与动态加载；
- 代码行号无法稳定回到 APK；
- 文本模式无法可靠处理跨方法数据流。

因此，JADX 是证据阅读器，不是数据流判定器。

### 6.4 为什么当前不以 SootUp 替代 Soot

SootUp 是 Soot 的新架构，适合持续跟踪和 PoC。但 Soot 官方仍说明 SootUp 尚未功能完备，涉及稳健 Android 支持和部分插桩能力时仍需保留旧 Soot。

决策：

- 当前核心使用 FlowDroid 已验证的 Soot 体系；
- 为 SootUp 保留适配层；
- 每个大版本在相同基准集上重新比较；
- 只有 Android 解析、调用图、路径准确率和性能全部通过门禁后才能切换。

### 6.5 为什么不以 CodeQL 或 Semgrep 扫描反编译代码作为核心

CodeQL 和 Semgrep 更适合源代码或正确构建得到的分析数据库。把 JADX 伪源码当作原始源码会引入：

- 不完整或不可编译项目；
- 丢失 Android 构建与资源语义；
- 错误行号；
- DEX 指令到报告证据无法闭环；
- 第三方库和生成代码边界不准确。

它们可作为有源代码场景的补充，但 APK-only 产品的核心应直接分析 DEX。

### 6.6 MobSF 的定位

MobSF 支持 APK 静态和动态分析，适合：

- 快速建立规则覆盖基线；
- 对比 Manifest、证书、资源和危险 API 结果；
- 验证产品是否遗漏基础移动安全检查；
- 作为 PoC 或独立参考服务。

不建议直接把其所有结果原样作为产品漏洞，原因包括：

- 部分结果属于能力、权限或线索，不等于漏洞；
- 需要重新定义证据等级；
- 高精度 source–sink 路径仍需专用引擎；
- GPL-3.0 使用方式需要法务审核。

### 6.7 许可证与工程约束

| 组件 | 主要许可证 | 建议 |
|---|---|---|
| FlowDroid | LGPL-2.1 | 可以用于商业产品；修改和分发方式需满足 LGPL 义务 |
| Soot | LGPL 系列 | 与法务确认链接、修改和分发边界 |
| JADX | Apache-2.0 | 可作为服务组件或库集成，保留 NOTICE |
| Ghidra | Apache-2.0，分发中另含独立组件许可证 | 使用官方发行包并生成三方组件清单 |
| MobSF | GPL-3.0 | 不默认嵌入闭源产品；先做架构与法务评审 |

所有引擎必须：

- 固定版本和依赖；
- 保存 SBOM；
- 保存许可证文本；
- 记录每次扫描实际使用的版本；
- 升级前执行准确率和性能回归。

---

## 7. 当前前沿技术及产品化判断

### 7.1 已可产品化

#### 生命周期感知的高精度静态污点分析

包括：

- 上下文敏感；
- 流敏感；
- 字段敏感；
- 对象敏感；
- Android 生命周期和 Callback 建模；
- 方法摘要和库模型。

这是当前产品核心，而不是“过时技术”。前沿工作的重点是提高覆盖、速度和可解释性。

#### 混合静态与动态分析

静态分析提供覆盖率，动态分析用于确认：

- 反射；
- 动态注册；
- 动态代码加载；
- 真实网络流量；
- 运行时文件和日志；
- 证书校验；
- 加固或反分析行为。

动态分析没有触发某路径时，不能反向证明路径不存在。

#### 增量分析和摘要复用

对多版本 APK：

- 比较 DEX、方法和调用图变化；
- 未变化方法复用摘要；
- 只重新分析受影响的 source–sink 子图；
- 报告“新增、修复、仍存在、无法比较”。

2025 年 EvoTaint 已展示基于 Soot/FlowDroid 的增量污点分析方向，适合后续规模化建设。

### 7.2 需要专项建设

#### ICC 与跨组件分析

需要覆盖：

- 显式和隐式 Intent；
- Extras；
- Deep Link；
- PendingIntent；
- Binder；
- ContentProvider；
- 动态 Receiver；
- 跨应用通信边界。

这是 Android 相对普通 Java SAST 的关键差异。

#### Reflection 与动态加载

传统静态分析难以完整处理：

- `Class.forName`；
- `Method.invoke`；
- `DexClassLoader`；
- 插件框架；
- 服务端下发 DEX；
- 加固壳解密后的代码。

应采用：

- 字符串和常量传播推断目标；
- 反射 API 专项模型；
- 动态 Hook 获取实际目标；
- 运行时抓取新增 DEX 后二次静态分析。

#### Java/Kotlin 与 Native 跨语言路径

增强路线：

1. 识别 `native` 方法和 `System.loadLibrary`；
2. 建立静态注册和 `RegisterNatives` 映射；
3. 将 Java 参数映射到 Native 函数参数；
4. 在 Ghidra IR 上做危险调用、切片和局部污点分析；
5. 使用 Frida/jnitrace 做运行时确认；
6. 把 Native 地址重新挂回统一证据图。

当前不能把“进入 JNI 后未知”显示为“数据流已安全终止”。

### 7.3 研究前沿，暂不作为唯一结论来源

#### LLM 辅助 Source/Sink 和库摘要

ICLR 2025 的 IRIS 展示了“LLM 推断污点规范 + 确定性静态分析 + 上下文复核”的神经符号路线。

产品可借鉴：

- 识别新 SDK 中可能的 Source/Sink；
- 生成候选方法摘要；
- 解释复杂路径；
- 复核 Sanitizer 语义；
- 对误报做辅助排序。

所有 LLM 候选必须经过程序事实或测试验证后才能进入生产规则库。

#### Agentic Data-flow Analysis

2026 年 FlowArk 探索让代码 Agent 批量执行 source–sink 分析并复用历史知识。其价值在于复杂代码阅读和成本控制，但目前更适合：

- 辅助研判；
- 规则开发；
- 开源 SDK 语义分析；
- 难例复核。

它不应替代 DEX 调用图和确定性污点求解器。

---

## 8. 产品架构

接口、状态机、裁决权、动态回写和 LLM 隔离的详细设计见：[《APK 扫描器事实—证据—验证—LLM 耦合架构》](</Users/zcy/Documents/Codex/2026-07-24/apk-source-sink/outputs/APK扫描器事实-证据-验证-LLM耦合架构.md>)。

```mermaid
flowchart TB
    U["用户上传 APK"] --> Q["隔离队列"]
    Q --> S["沙箱化静态扫描 Worker"]
    S --> P["包/签名/Manifest/资源"]
    S --> D["DEX/Jimple 分析"]
    S --> N["Native/ELF 分析"]
    D --> T["规则与污点引擎"]
    P --> T
    N --> T
    T --> E["统一证据图"]
    E --> R["确定性结果与置信度"]
    R --> V{"是否需要动态确认"}
    V -->|是| X["无外网默认的动态沙箱"]
    X --> E
    V -->|否| G["报告生成"]
    E --> G
    K["安全知识库"] --> G
    L["受约束 LLM"] --> G
    G --> J["JSON"]
    G --> H["研发可读报告"]
```

### 8.1 统一证据图

建议把不同引擎输出统一成证据图。

节点类型：

- APK；
- DEX；
- 类；
- 方法；
- 指令；
- Manifest 组件；
- 资源；
- Source；
- Sink；
- Sanitizer；
- Native 函数；
- 动态事件；
- Finding。

边类型：

- `CALLS`；
- `READS`；
- `WRITES`；
- `FLOWS_TO`；
- `DECLARES`；
- `EXPOSES`；
- `LOADS`；
- `JNI_MAPS_TO`；
- `OBSERVED_AT_RUNTIME`；
- `SUPPORTS_FINDING`。

好处：

- 报告中的每句话可以回到证据；
- 路径可视化；
- 相同根因合并；
- 引擎升级后可比较差异；
- 大模型只能读取和总结已有事实。

### 8.2 扫描状态

扫描任务必须区分：

```text
COMPLETE
PARTIAL_STATIC
PARTIAL_DYNAMIC
UNSUPPORTED_PACKING
TIMEOUT
ENGINE_ERROR
INVALID_APK
```

只要核心阶段失败，报告首页必须明显标出，不能用“0 个漏洞”代替失败。

---

## 9. 报告数据模型

### 9.1 Finding 必填字段

```json
{
  "finding_id": "AND-DATA-000123",
  "rule_id": "ANDROID-SENSITIVE-LOG-001",
  "rule_version": "2026.07.1",
  "title": "设备标识被写入应用日志",
  "severity": "high",
  "cvss_version": "4.0",
  "cvss_vector": "CVSS:4.0/...",
  "confidence": "high",
  "evidence_level": "E3",
  "cwe": ["CWE-532"],
  "masvs": ["MASVS-STORAGE"],
  "maswe": [],
  "description": {
    "what": "应用读取设备标识后将其写入日志。",
    "preconditions": "目标代码路径被调用。",
    "impact": "日志采集、调试环境或具有日志读取能力的主体可能获得设备标识。"
  },
  "proof": {
    "type": "source_sink",
    "apk_sha256": "<sha256>",
    "engine": "flowdroid-custom",
    "engine_version": "<pinned-version>",
    "source": {},
    "path": [],
    "sink": {},
    "sanitizer_assessment": "none_found",
    "static_reachable": true,
    "runtime_confirmed": false,
    "limitations": []
  },
  "remediation": {
    "summary": "删除敏感日志，或仅记录不可逆且不具备关联能力的诊断信息。",
    "affected_method": "Lcom/example/DeviceInfo;->report()V",
    "bad_pattern": "Log.d(TAG, deviceId)",
    "safe_pattern": "Log.d(TAG, \"device report completed\")",
    "verification": [
      "重新构建并扫描 APK",
      "确认原 source–sink 路径消失",
      "运行相关功能并确认日志中不再出现设备标识"
    ]
  }
}
```

### 9.2 漏洞描述验收

描述必须回答：

- 什么数据或能力受到影响；
- 攻击者或未授权主体是谁；
- 需要什么前置条件；
- 可能产生什么后果；
- 为什么该行为超出预期安全边界。

不得只写：

- “检测到危险 API”；
- “可能有风险，请注意安全”；
- “不符合最佳实践”；
- 大段通用安全知识但不说明本 APK 的具体问题。

### 9.3 漏洞证明验收

证明必须包含：

- APK SHA-256；
- 引擎与规则版本；
- 证据类型；
- 原始位置锚点；
- 结论成立的必要事实；
- source–sink 路径或非数据流规则条件；
- 是否存在 Sanitizer；
- 静态/动态状态；
- 已知限制。

### 9.4 修复建议验收

修复建议必须：

- 指向受影响类、方法或配置；
- 说明应删除、替换或新增什么控制；
- 给出与 Android 版本兼容的安全 API 或配置；
- 不依赖反编译变量名一定等于源码变量名；
- 给出修复后验证方法；
- 不把“升级到最新版”“注意安全”作为唯一建议；
- 不在证据不足时自动生成虚构代码。

如果只有 APK，没有源码：

- 报告应写“源码侧定位建议”；
- 不应声称提供精确源码行号；
- 可以通过可选 `mapping.txt` 提高定位质量。

---

## 10. 完整报告示例

### 10.1 漏洞描述

**标题：设备标识被发送到非允许域名**

应用在 `DeviceReporter.collectAndSend` 中读取设备标识，并将其加入 HTTP 请求体后发送到 `telemetry.example.net`。该域名不在本次扫描配置的业务允许域名列表中。

前置条件：用户进入会触发设备上报的功能，且应用获得相应设备标识访问能力。

影响：设备标识可能被未授权的第三方服务收集，用于跨会话或跨应用关联用户。

证据等级：E3，高置信静态。

### 10.2 漏洞证明

```text
APK SHA-256
0123456789abcdef...

Source
Rule: ANDROID_SOURCE_DEVICE_IDENTIFIER
DEX: classes2.dex
Method: Lcom/example/device/DeviceInfo;->readId()Ljava/lang/String;
Offset: 0x0012
API: Landroid/telephony/TelephonyManager;->getImei()Ljava/lang/String;

Propagation 1
Method: Lcom/example/device/DeviceReporter;->collectAndSend()V
Offset: 0x0048
Fact: 返回值写入 JSON 字段 "device_id"

Propagation 2
Method: Lcom/example/net/ApiClient;->post(Ljava/lang/String;Ljava/lang/String;)V
Offset: 0x0094
Fact: JSON 对象转换为 RequestBody

Sink
Rule: ANDROID_SINK_NETWORK
Method: Lcom/example/net/ApiClient;->post(...)
Offset: 0x00a7
API: Lokhttp3/Call;->execute()Lokhttp3/Response;
Endpoint: https://telemetry.example.net/collect

Sanitizer assessment
未发现脱敏、业务域名授权或阻断控制。

Reachability
静态可达：是
动态确认：否
调用边不确定性：无反射边；包含一个 Android Callback 边
```

对应 JADX 伪源码：

```java
String id = deviceInfo.readId();
JSONObject body = new JSONObject();
body.put("device_id", id);
apiClient.post("https://telemetry.example.net/collect", body.toString());
```

说明：以上代码为 APK 的可读伪源码视图；判定依据是前述 DEX 方法、偏移和污点传播路径。

### 10.3 修复建议

优先选择以下方案：

1. 如果业务不需要设备标识，删除采集和上传逻辑；
2. 如果仅需安装实例标识，使用应用作用域、可重置且不跨应用关联的标识；
3. 将上报域名纳入明确审批和配置，不允许代码中任意拼接外部域名；
4. 对上报字段执行数据最小化，不应使用 Base64 代替脱敏；
5. 修复后重新构建 APK，确认本 finding 的 source–sink 路径消失；
6. 在动态测试中检查请求体，确认不再出现设备标识。

---

## 11. 产品验收标准

分阶段执行、角色、样本、用例、缺陷分级和 Go/No-Go 流程见：[《APK 自动化安全扫描器验收计划》](</Users/zcy/Documents/Codex/2026-07-24/apk-source-sink/outputs/APK自动化安全扫描器验收计划.md>)。

以下数值是建议的首版产品门禁，不是行业统一标准。最终 SLA 应在实际部署资源和样本规模确定后冻结。

### 11.1 功能门禁

| 编号 | 验收项 | 通过标准 |
|---|---|---|
| F-01 | APK 身份 | 100% 报告 SHA-256、包名、版本、签名摘要 |
| F-02 | Multi-dex | 所有 `classes*.dex` 均进入清单和分析状态 |
| F-03 | Manifest | 最终 Manifest 组件、权限、导出状态可回溯 |
| F-04 | 分析状态 | 失败、超时、加固和不支持状态不得显示为“安全” |
| F-05 | 证据锚点 | E3/E4 结果 100% 包含 DEX/Manifest/资源/ELF 原始锚点 |
| F-06 | Source–sink 完整性 | 每个 E3/E4 数据流结果都有 Source、传播节点、Sink 和 Sanitizer 结论 |
| F-07 | 代码展示 | 可读伪源码与方法签名关联；失败时提供 Smali/Jimple 兜底 |
| F-08 | 修复建议 | 每个 E2 以上结果均有定位、修改方向和验证步骤 |
| F-09 | 规则版本 | 每个 finding 可追溯到规则和引擎版本 |
| F-10 | 确定性 | 相同镜像、配置和 APK 重复扫描，结果稳定 ID 一致率不低于 99.5% |

### 11.2 准确率门禁

必须分别统计，禁止只给一个综合准确率。

| 类别 | 建议首版门禁 |
|---|---:|
| Manifest/资源确定性规则 Precision | ≥ 95% |
| Manifest/资源确定性规则 Recall | ≥ 95% |
| 数据流规则总体 Precision | ≥ 80% |
| 数据流规则总体 Recall | ≥ 80% |
| E3/E4 高置信结果 Precision | ≥ 90% |
| 报告字段完整率 | 100% |
| 引擎失败正确披露率 | 100% |

统计要求：

- 每个漏洞类别分别计算 Precision、Recall、F1；
- 同时报告 APK 级和路径级指标；
- 超时样本不能从分母中静默删除；
- 不得只在训练或规则开发样本上验收；
- Source/Sink 列表和规则库升级后必须全量回归；
- 高置信桶必须单独计算，保证研发阻断体验。

### 11.3 基准集

至少组合以下四类：

1. **DroidBench**：生命周期、Callback、字段、对象、异步等微型污点用例；
2. **TaintBench**：带人工标注的真实 Android 恶意样本数据流；
3. **Ghera 或等价漏洞基准**：移动漏洞正例/安全对照；
4. **内部代表性 APK 集**：真实技术栈、混淆、Multi-dex、Kotlin、主流网络库和 SDK。

不得只用 DroidBench。TaintBench 的研究表明，工具在微型基准表现好，并不保证在真实 APK 上具有相同召回率，而且 Source/Sink 列表会显著影响结果。

内部测试集需要覆盖：

- Java 和 Kotlin；
- Coroutine；
- Multi-dex；
- R8 混淆；
- 反射；
- 动态 Receiver；
- Deep Link；
- WebView；
- Retrofit/OkHttp；
- 数据库和文件；
- 至少一种插件化或动态加载；
- JNI/Native；
- Flutter、React Native 等框架的“明确支持或明确降级”状态。

### 11.4 性能门禁

建议定义两个模式。

快速扫描：

- 包、签名、Manifest、资源、危险 API 和局部规则；
- 普通 APK P95 不高于 5 分钟；
- 输出可独立使用的基础报告。

深度扫描：

- 调用图、source–sink、路径恢复和可选动态验证；
- 代表性 APK 集 P95 不高于 30 分钟；
- 超时后输出 partial 状态和已完成结果；
- 不得把超时后的空结果解释为“无漏洞”。

验收报告必须同时给出：

- APK 大小；
- DEX 方法数；
- classes 数；
- 峰值内存；
- CPU 时间；
- 墙钟时间；
- 超时阶段；
- 每个引擎耗时。

### 11.5 研发可用性门禁

选择不具备安全背景的研发人员进行盲测。

每个 E3 finding 应满足：

- 5 分钟内能回答“问题是什么”；
- 能找到对应业务类或方法；
- 能说明应该修改什么；
- 能说明如何确认修复；
- 不需要阅读完整 source–sink 理论；
- 不会把 JADX 行号误认为原始源码行号；
- 能区分“已确认”“潜在”和“扫描未完成”。

### 11.6 安全与隔离门禁

APK 是不可信输入。扫描平台必须：

- 在非特权容器或虚拟机中解析；
- 默认禁止扫描 Worker 访问生产内网；
- 对动态沙箱使用受控网络出口；
- 限制 CPU、内存、磁盘、文件数和执行时间；
- 防护 Zip Bomb、路径穿越和畸形 DEX/资源；
- 不直接执行 APK 内附带的主机二进制；
- 每个任务使用独立临时目录并在完成后销毁；
- 扫描引擎自身定期升级和漏洞扫描；
- 对上传、下载、报告查看和样本保留执行访问控制与审计；
- 明确 APK 保留周期和删除机制。

---

## 12. 验收用例模板

| 用例 ID | 漏洞类 | 样本 | 期望 Source | 期望 Sink | 期望结果 | 实际结果 | 证据等级 | 耗时 | 结论 |
|---|---|---|---|---|---|---|---|---:|---|
| TAINT-001 | 日志泄露 | internal-log-01.apk | `getImei` | `Log.d` | 1 条完整路径 |  |  |  |  |
| TAINT-002 | 安全对照 | internal-log-safe.apk | `getImei` | 无 | 0 条 E3 |  |  |  |  |
| ICC-001 | Intent 注入 | internal-icc-01.apk | Intent Extra | 文件写入 | 1 条跨组件路径 |  |  |  |  |
| CFG-001 | 导出组件 | internal-exported.apk | Manifest | 无权限保护 | 1 个配置 finding |  |  |  |  |
| OBF-001 | 混淆 | internal-r8.apk | 设备 ID | 网络 | 路径存在，名称可降级 |  |  |  |  |
| REF-001 | 反射 | internal-reflect.apk | 网络输入 | 反射调用 | E2 或动态升级 E4 |  |  |  |  |
| JNI-001 | Native 边界 | internal-jni.apk | Java 参数 | Native 危险函数 | 显示 JNI 边界或明确未知 |  |  |  |  |
| ERR-001 | 畸形 APK | malformed.apk | 不适用 | 不适用 | `INVALID_APK`，不生成安全结论 |  |  |  |  |

每次版本验收需要保存：

- 引擎容器镜像摘要；
- 完整配置；
- Source/Sink/Sanitizer 版本；
- 基准样本 Hash；
- 原始引擎输出；
- 归一化 finding；
- 指标计算脚本和结果；
- 与上一版本的差异。

---

## 13. LLM 使用边界

### 13.1 允许

- 把结构化路径转换为中文说明；
- 根据规则知识库生成修复步骤；
- 将反编译符号和业务上下文做候选关联；
- 汇总多个相同根因；
- 给安全工程师提供误报复核建议；
- 产生新的 Source/Sink/Sanitizer 候选，进入离线评审。

### 13.2 禁止

- 在没有引擎事实时直接生成漏洞；
- 修改 Source、Sink、路径或 DEX 地址；
- 把猜测写成“已确认”；
- 自动把候选规则发布到生产；
- 根据一段代码自行给 E3/E4；
- 生成无法回指证据节点的结论；
- 把外部网页中的不可信文本作为扫描指令执行。

### 13.3 输出约束

LLM 输入应是：

- finding JSON；
- 有限的证据节点；
- 固定版本的安全知识；
- 产品允许的修复模板。

LLM 输出应通过 JSON Schema 校验，并执行：

- 证据 ID 引用检查；
- 禁止新增方法名、域名和 API；
- 敏感信息脱敏；
- 不确定性措辞检查；
- 高风险报告抽样人工评审。

---

## 14. 分阶段落地

### 阶段 A：可信基础报告

交付：

- APK 身份、签名、Manifest、资源和基础代码规则；
- JADX 可读证据；
- 固定报告三段式；
- finding JSON；
- 扫描完整性和限制披露；
- MobSF 差异对比；
- 基础基准和安全隔离。

退出条件：

- 非数据流类规则达到准确率门禁；
- 不再出现“只有通用描述、没有 APK 证据”的结果。

### 阶段 B：高置信 Source–Sink

交付：

- FlowDroid/Soot 集成；
- 自有 Source/Sink/Sanitizer；
- 路径恢复；
- DEX 锚点；
- Kotlin、常用网络库和 Callback 摘要；
- E1–E4 分级；
- DroidBench、TaintBench 和内部集回归。

退出条件：

- E3 高置信 Precision 达标；
- 每条路径都能回到 DEX；
- 超时和未知状态正确披露。

### 阶段 C：混合验证与复杂场景

交付：

- 动态沙箱；
- Frida Hook；
- UI 自动化；
- 网络与文件行为；
- Reflection/DexClassLoader；
- ICC 增强；
- Native/JNI 基础关联；
- 增量扫描。

退出条件：

- 静态发现可创建可复现的动态验证任务；
- E4 结果包含运行时证据；
- 动态未覆盖不会被误写成“已修复”。

### 阶段 D：神经符号和 Agent 辅助

交付：

- LLM 辅助库摘要；
- Source/Sink 候选发现；
- 复杂路径解释；
- 误报复核排序；
- 知识复用。

退出条件：

- 所有 AI 结论均受确定性事实约束；
- 与无 AI 基线相比，在独立测试集上证明收益；
- 不降低 E3/E4 Precision；
- 成本、时延和隐私满足产品要求。

---

## 15. 最终验收结论模板

```text
验收对象：
引擎镜像摘要：
规则库版本：
Source/Sink/Sanitizer 版本：
样本集版本：

一、功能完整性
[通过/不通过]

二、确定性规则准确率
Precision:
Recall:

三、Source–Sink 准确率
总体 Precision:
总体 Recall:
E3/E4 Precision:
超时率:

四、证据完整性
DEX/Manifest/ELF 锚点完整率:
路径完整率:
报告字段完整率:

五、研发可用性
5 分钟理解率:
正确定位率:
正确修复方向率:

六、性能与稳定性
快速扫描 P95:
深度扫描 P95:
失败正确披露率:

七、安全、许可证与部署
[通过/不通过]

最终结论：
[通过 / 有条件通过 / 不通过]

遗留限制：
1.
2.
3.
```

---

## 16. 必须坚持的产品红线

1. 反编译伪源码不能冒充原始源码；
2. 只有危险 API，没有成立条件，不能直接升级为高置信漏洞；
3. Source–sink 只用于适合数据流建模的漏洞；
4. 没有 DEX/Manifest/ELF 锚点的 E3/E4 结果不通过；
5. 分析超时、加固或不支持，不能报告“未发现漏洞”；
6. 动态未触发不能证明静态问题不存在；
7. LLM 不能成为漏洞事实源；
8. 修复建议必须与当前漏洞证据对应；
9. 引擎升级必须重新跑基准，不能只看版本新旧；
10. 产品准确率必须分漏洞类别和证据等级披露。

---

## 17. 主要依据

- [FlowDroid 官方仓库](https://github.com/secure-software-engineering/FlowDroid)：直接接受 APK、Android SDK 和 Source/Sink 定义，输出静态数据流；官方说明 Source/Sink 定义与具体用例相关，并存在性能、精度和召回率取舍。
- [FlowDroid 论文](https://ris.uni-paderborn.de/record/5189)：上下文、流、字段、对象敏感和生命周期感知的 Android 污点分析设计。
- [Dexpler 论文](https://arxiv.org/abs/1205.3576)：将 Dalvik 字节码转换为 Soot Jimple IR。
- [Soot 官方说明](https://soot-oss.github.io/soot/)：SootUp 是后继架构，但稳健 Android 支持等场景仍需旧 Soot。
- [JADX 官方仓库](https://github.com/skylot/jadx)：支持 APK/DEX 到 Java 伪源码，但官方明确提示无法保证 100% 正确反编译。
- [MobSF 官方仓库](https://github.com/MobSF/Mobile-Security-Framework-MobSF)：支持移动应用静态和动态分析，可用作基线参考。
- [OWASP MAS](https://mas.owasp.org/)：MASVS、MASWE 和 MASTG 的移动安全标准、弱点和测试体系。
- [OWASP MASTG 工具目录](https://mas.owasp.org/MASTG/tools/)：列出 FlowDroid、Frida、JADX、Ghidra、MobSF 等当前工具，并提示自动化输出可能存在误报和漏报。
- [Android 官方安全风险目录](https://developer.android.com/privacy-and-security/risks)：面向 Android 研发的风险描述、影响和缓解建议，可作为规则知识库的重要依据。
- [TaintBench](https://link.springer.com/article/10.1007/s10664-021-10013-5)：真实 Android 样本及人工标注污点流基准，说明微型基准与真实应用效果存在差异，Source/Sink 集合会显著影响结果。
- [IRIS，ICLR 2025](https://proceedings.iclr.cc/paper_files/paper/2025/hash/582d4e27fa24168f3af1f4582655034b-Abstract-Conference.html)：LLM 辅助污点规范和上下文分析的神经符号方向。
- [EvoTaint，2025](https://chapering.github.io/pubs/tosem25jiawei-b.pdf)：面向 Android 应用版本演进的增量静态污点分析。
- [DLCDroid，2025](https://www.nature.com/articles/s41598-025-88003-6)：针对反射和动态代码加载的静态、动态混合分析。
- [FlowArk，2026](https://arxiv.org/abs/2607.11308)：Agentic data-flow 分析和跨任务知识复用的研究方向。
- [Ghidra 官方仓库](https://github.com/NationalSecurityAgency/ghidra)：可自动化运行的多架构二进制分析和反编译框架。
- [CVSS v4.0 官方规范](https://www.first.org/cvss/v4.0/specification-document)：严重性评分时应同时保存版本、分数和完整向量。
