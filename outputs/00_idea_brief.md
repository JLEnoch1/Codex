# 00 Idea Brief：面向研发的 APK 安全修复报告

状态：Accepted；`EXP-001` 已通过  
当前阶段：Freeze product boundaries  
构想分类：Product candidate  
日期：2026-07-24

## 1. Spark

触发该构想的观察是：

- APK 自动化扫描可以产生安全告警，但目标研发工程师通常不具备移动安全和静态程序分析背景；
- 仅给出漏洞名称或危险 API，研发无法判断问题为什么成立；
- 仅展示 JADX 反编译代码，也无法证明漏洞成立，因为伪源码可能失真，且缺少数据传播和原始位置依据；
- 一份真正可用于修复的报告需要同时回答：
  1. 问题是什么；
  2. APK 中什么事实证明问题存在；
  3. 应修改什么，以及如何验证修复。

当前已形成的方向性原则是：漏洞结论必须来自可回溯、可重放的确定性证据；反编译文本和生成式模型不能成为漏洞裁决器。

这些原则中的技术可行性已由 `EXP-001` 在一个固定、授权、单 DEX、未混淆场景中验证；对真实大型 APK 的外推和研发用户价值仍是待验证假设。

## 2. Problem hypothesis

### Target user

唯一首要用户是：

> 收到 APK 扫描结果、需要完成漏洞修复，但不具备安全分析专业知识的 Android 研发工程师。

### Context

用户处于版本发布前或安全整改阶段，能够提供明确授权的 APK，但不一定能够立即提供完整源码、构建环境或安全专家支持。

### Primary problem

研发工程师难以从传统自动化告警中确认漏洞是否真实、定位数据如何从敏感来源到达危险位置，并把结论转换为可执行的源码修改。

### Current cost hypothesis

该问题可能造成：

- 研发在安全、测试和业务团队之间反复确认；
- 因证据不足而忽略真实风险；
- 因误报或模糊建议进行无效修改；
- 修复后无法判断原数据流是否真正消失。

当前确认耗时、误报处理耗时和返工次数尚无基线数据，标记为 `TBD-NONBLOCKING`。它不阻塞最便宜的技术证伪。

## 3. Desired outcome

对一个明确授权的 APK，研发工程师获得一个可离线查看的修复报告。对于首个受控漏洞场景，报告能够：

- 明确描述受影响数据、危险去向和潜在影响；
- 展示可回到 APK 的 DEX 方法与指令锚点；
- 展示完整 Source–Sink 传播路径；
- 给出由确定性规则产生的 E3 高置信静态结论；
- 提供与证据关联的 Java 风格可读代码视图；
- 提供确定性模板修复建议和修复验证步骤；
- 在分析失败或超时时明确显示证据不足，而不是显示“安全”。

可观察的用户变化：

> 目标研发无需安全人员口头补充，即可指出问题所在的方法、数据来源、危险出口、修复方向和验证方式。

初始可观察目标：

- 正例报告中的每个事实均可回到 APK 原始锚点；
- 负例不会产生目标漏洞结论；
- 一名目标研发能在 5 分钟内正确复述问题和修复方向。

上述目标只适用于首个固定场景，不代表完整移动安全扫描能力。

## 4. Existing alternatives

用户目前可能采用以下方式：

1. 由安全人员使用 JADX、Smali、动态调试和人工代码阅读完成分析，再编写报告；
2. 使用通用移动安全扫描器，人工筛选危险权限、配置和 API 告警；
3. 直接阅读 JADX 伪源码并凭经验判断；
4. 在能够取得源码和构建系统时使用源代码 SAST；
5. 把告警转交安全团队确认，研发等待结论。

这些替代方式的实际使用比例、平均处理时间和准确性目前未经调研，标记为 `TBD-NONBLOCKING`。

本构想并不假设自动化报告能够替代人工安全审计；它首先尝试减少一个固定、可证明数据流场景的确认和修复成本。

## 5. Critical assumptions

| ID | Type | Assumption | Current status | Disconfirming evidence |
|---|---|---|---|---|
| ASM-001 | Value | 研发真正需要的是“描述 + 证明 + 修复”，而不只是更多告警 | Assumed | 目标研发即使获得完整证据仍无法采取行动，或只需要安全人员结论 |
| ASM-002 | Feasibility | 候选 DEX 污点引擎能在固定资源内恢复一个真实 Source–Sink 路径 | Validated for EXP-001 only | 扩大样本后出现漏报、关键传播节点丢失、持续超时或结果不稳定 |
| ASM-003 | Evidence | 分析路径可以稳定映射到 DEX 方法和指令位置 | Validated for EXP-001 only | 扩大样本后只能给出 API 名称或伪源码行号，无法回到 APK |
| ASM-004 | Rendering | 候选反编译器能为相关方法提供有用视图，且失败时不影响事实结论 | Technically validated for EXP-001 | 研发盲测无法利用视图定位，或系统必须依赖伪源码才能裁决 |
| ASM-005 | Access | 团队可以提供自有源码构建、明确授权的正例和负例 APK | Validated for EXP-001 fixtures | 后续样本无法证明授权、源码版本、签名或 APK 身份 |
| ASM-006 | Safety | 首次实验可以在单租户、默认无外网环境执行，不触达真实业务系统 | Validated for local experiment | 后续必须访问真实接口、使用真实凭据或扫描未授权 APK |
| ASM-007 | Product | 一个固定数据流场景足以证伪核心价值和技术可行性 | Technical part validated；value unverified | 目标研发获得报告后仍无法独立定位和修复 |

### Candidate technologies

FlowDroid/Soot 和 JADX 的当前地位为首个场景的暂定基线：

- FlowDroid/Soot 候选负责产生 DEX 级静态数据流事实；
- JADX 候选负责产生可读视图；
- 两者已通过 `EXP-001` 的正例、负例、锚点、资源和稳定性实验；
- 该通过只适用于首个固定场景，不能据此宣称完整产品能力。

动态验证、LLM、Native 分析、多租户 SaaS、图数据库、搜索索引和自动修复均不参与首次证伪。

## 6. Cheapest falsification

### Experiment

实验 ID：`EXP-001`  
名称：授权 APK 的设备标识到非允许网络域名静态数据流

### Fixture

使用团队自有源码构建并签名的两个 APK：

正例：

```text
Settings.Secure.ANDROID_ID
→ 一个或多个应用方法传播
→ HttpURLConnection 对应的网络写入
→ https://collector.invalid/upload
```

负例：

```text
读取 Settings.Secure.ANDROID_ID
→ 网络请求只发送固定非敏感字符串
→ 不存在设备标识到网络 Sink 的数据流
```

Fixture 约束：

- 单 DEX；
- 未混淆；
- APK 不大于 20 MB；
- 方法数不大于 20,000；
- 只启用一个目标规则；
- 使用 `.invalid` 保留域名，不访问真实服务；
- 保存源码提交、构建方式、APK SHA-256 和签名证书摘要。

### Execution boundary

```text
Deployment: 单租户、本地或内网
Network: 静态分析 Worker 默认无外网
Concurrency: 1
CPU: 4 vCPU
Memory: 8 GiB
Timeout: 10 分钟
Runs: 相同输入和配置重复 3 次
Output: 本地内容寻址 Run Bundle
```

首次实验不引入 Web 上传、PostgreSQL、对象存储、动态沙箱、LLM 或 Native 分析。

### Evidence to collect

- 两个 APK 的授权与身份材料；
- 每次运行的固定配置摘要；
- 原始候选引擎输出；
- 正例的 Source、传播节点和 Sink；
- 每个路径节点的 DEX Anchor；
- 负例的目标规则结果；
- 可读方法视图及映射置信度；
- 确定性 Finding JSON；
- 确定性 JSON/HTML 模板报告；
- 三次运行的 Finding 与 Evidence ID 对比；
- 时间、峰值内存、退出状态和失败信息。

### Falsification conditions

出现任一情况，即否定或暂停当前核心假设：

1. 正例无法产生完整 Source–Sink 路径；
2. 负例产生目标 E3 Finding；
3. Source、Sink 或关键传播节点无法回到 DEX Anchor；
4. 结论必须依赖 JADX 文本或人工猜测才能成立；
5. 相同输入、配置和候选版本重复运行产生不同 Finding Core；
6. 受控小型 Fixture 在 4 vCPU、8 GiB、10 分钟内不能完成；
7. 分析失败或超时被输出为“未发现漏洞”；
8. 无法取得 Fixture 的明确授权和可重建身份材料。

JADX 视图失败本身不否定污点分析可行性，但如果没有任何可读兜底证据，则否定“报告对研发可用”的假设。

### Positive result

实验成功只说明：

- 一个固定、授权、未混淆、单 DEX 场景可以形成确定性静态数据流报告闭环；
- 候选引擎值得进入更广的产品边界和垂直切片设计。

实验成功不说明：

- 已达到完整产品准确率；
- 已支持真实大型、混淆、Multi-dex、反射、ICC、Native 或跨端框架 APK；
- 已验证动态分析、LLM 或 SaaS；
- 可以扫描任何第三方 APK。

### Experiment result

`EXP-001` 于 2026-07-24 完成并通过：

- 正例三轮各产生 1 条完整路径；
- 负例三轮各产生 0 条目标路径；
- 6 个路径节点全部绑定到精确 DEX 指令；
- 三轮 Finding Core 相同；
- 单轮墙钟时间不超过 1.16 秒，最大 RSS 不超过 257,900,544 bytes；
- 授权、源码 commit、APK/DEX SHA-256 和签名证书身份齐全；
- 失败与成功零结果已能区分。

证据入口：[EXP-001 实验验收报告](EXP-001/EXP-001-report.md)。

### Next evidence-producing action

该行动已完成。`01_product_brief.md` 和 `02_vertical_slice.md` 均已接受；后续阶段与接受状态由下游 owning document 和根 `decision_log.md` 记录，本 Idea Brief 不再重复维护实施顺序。

## 7. Disposition

分类：**Product candidate**

理由：

- 目标用户和主要问题已经明确；
- 期望结果可以观察；
- `EXP-001` 已提供首个固定场景的技术可行性证据；
- 用户已接受该首个产品切片及其单租户、本地、一个规则边界；
- 产品价值仍需通过目标研发盲测验证；
- 五份上游文档均已接受，最终结构与语义 readiness 已通过；当前可交接到 Spec-Kit，但仍不能直接实现。

### Gate status

| Gate | Status | Reason |
|---|---|---|
| Idea brief | Passed | 用户、问题、结果和首个实验均已明确且有证据 |
| Product boundary | Passed | 用户已接受固定首切片，`01_product_brief.md` 已创建 |
| Vertical slice | Passed | `SCN-001` 已接受，见 `DEC-003` |
| System design | Passed | `03_system_design.md` 已接受，见 `DEC-005` |
| Acceptance plan | Passed | `04_acceptance_plan.md` 已接受，见 `DEC-007` |
| Spec-Kit | Ready | 五份文档、结构检查与六链路语义追踪均通过 |
| Implementation | Not ready | 尚未生成并接受 Spec-Kit constitution/spec/plan/tasks |

### Unknowns

Blocking unknowns：无。

`TBD-NONBLOCKING`

- 研发处理现有告警的时间与返工基线；
- 现有替代方案的实际使用比例；
- 目标研发对首次报告的 5 分钟盲测结果；
- 产品开发工期与预算。
