# 01 Product Brief：授权 APK 的确定性 Source–Sink 修复报告 MVP

状态：**Accepted product boundary**  
阶段：Freeze product boundaries  
接受日期：2026-07-24  
上游依据：[00_idea_brief.md](00_idea_brief.md)、[EXP-001 实验验收报告](EXP-001/EXP-001-report.md)、`DEC-001`

## 1. One-sentence product definition

面向缺少移动安全专业知识的 Android 研发工程师，产品通过本地 CLI 在单租户环境中接收一个明确授权、处于首期支持范围内的 APK，针对“设备标识流向非允许网络域名”这一个固定规则，生成包含扫描完成状态、DEX 原始锚点、完整 Source–Sink 路径、确定性 E3 结论、可读代码视图和模板修复步骤的离线 JSON/HTML 报告。

## 2. Target user and use context

### Primary user

唯一首要用户：

> 收到 APK 扫描报告、需要完成漏洞修复，但不具备移动安全或静态程序分析专业知识的 Android 研发工程师。

安全工程师、平台管理员和审计人员是协作角色，不是首版主要用户。首版不为其增加独立工作台或治理流程。

### Use context

- Android 版本发布前、安全整改或修复复测阶段；
- 研发能提供团队自有或已获得明确书面授权的 APK；
- 研发可能没有可用源码、原始构建环境或安全专家即时支持；
- 产品在单租户、本地或受控内网环境运行；
- 用户通过本地 CLI 提交 APK、授权引用、域名允许列表和输出目录；
- 报告可离线打开，研发据此定位问题、完成修改并重新提交 APK 验证。

## 3. Problem and current cost

### Primary problem

传统 APK 扫描告警通常只给出漏洞名称、权限、危险 API 或一段反编译代码。目标研发无法可靠回答：

1. 哪个敏感数据进入了程序；
2. 数据经过哪些应用方法传播；
3. 最终到达了什么危险位置和域名；
4. 结论是完整证据、潜在线索还是扫描未完成；
5. 应修改什么，以及如何确认修复有效。

### Current cost

当前成本假设包括：

- 研发、安全、测试和业务团队反复确认；
- 因证据不足忽略真实问题；
- 因误报或模糊建议进行无效修改；
- 修复后只消除表面 API，却没有消除原数据流；
- 把解析失败、超时或缺失结果错误理解为“没有漏洞”。

现有平均确认时间、返工次数和误报处理时间没有基线，标记为 `TBD-NONBLOCKING`。该未知不阻塞固定 MVP 边界，但必须在产品价值验收中采集。

## 4. Inputs and prerequisites

### Required inputs

| ID | Input | Requirement | Invalid or missing behavior |
|---|---|---|---|
| IN-001 | APK | 单个可读取、可解析的 Android APK | 拒绝或输出 `INCOMPLETE`，不得输出安全结论 |
| IN-002 | Authorization attestation | 样本负责人、授权范围、用途和时间必须可审计 | 缺失时拒绝启动扫描 |
| IN-003 | Allowed network domains | 明确的域名允许列表；允许为空，但必须由操作者显式确认 | 缺失时拒绝执行目标规则 |
| IN-004 | Pinned scan profile | 固定规则版本、分析配置摘要、资源上限和工具版本 | 无法解析或不完整时输出 `INCOMPLETE` |
| IN-005 | Local run request | 本地 CLI 指定 APK、授权引用、允许列表和本地输出目录 | 参数缺失时在分析前失败，不创建 Finding |

### Supported APK profile for MVP

- 明确授权；
- 单 APK、单 DEX；
- 未混淆；
- APK 不大于 20 MB；
- DEX method ID 不大于 20,000；
- Java/Dex 语义复杂度与 `EXP-001` Fixture 同等级；
- 目标端点为可静态解析的字符串常量；
- 不依赖反射、动态代码加载、ICC、Native 或跨端框架才能形成目标路径。

超出该范围不等于安全。产品必须返回 `UNSUPPORTED` 或 `INCOMPLETE`，并说明未覆盖原因。

### Prerequisites

- 单租户本地或受控内网部署；
- 静态分析过程默认无网络出口；
- 操作者有权读取、扫描和保留该 APK 及报告；
- 首版不需要源码、生产凭据、真实业务接口或移动设备；
- APK 不会被安装或执行。

## 5. User-visible outputs

### Scan outcome

每次扫描必须明确处于且只处于以下一种用户可见状态：

| State | Meaning | May be presented as safe? |
|---|---|---|
| `COMPLETE_FINDINGS` | 目标规则分析完成，存在一个或多个确定性 Finding | 否 |
| `COMPLETE_NO_TARGET_FINDING` | 目标规则分析完整完成，没有满足规则的完整路径 | 只能表述为“该规则未发现”，不能表述为 APK 安全 |
| `UNSUPPORTED` | APK、端点或程序特征超出首版支持范围 | 否 |
| `INCOMPLETE` | 解析、调用关系、污点分析、超时或内部步骤失败 | 否 |

### Report contents

对于 `COMPLETE_FINDINGS`，JSON/HTML 报告必须包含：

- 问题描述：敏感数据、危险去向、触发前提和影响；
- 证据等级、置信度和扫描覆盖状态；
- Source、传播节点和 Sink；
- 每个关键节点的 DEX 方法描述符和精确指令锚点；
- Sink 与非允许网络端点的确定性绑定证据；
- 未发现 Sanitizer 的结论或明确限制；
- Java 风格可读视图；失败时回退到中间表示或 DEX 指令视图；
- 模板化修复建议、受影响方法、坏模式、安全模式和复测步骤；
- APK、配置、工具和证据身份；
- 已知限制和“静态可达不等于运行时已发送”的披露。

对于 `COMPLETE_NO_TARGET_FINDING`、`UNSUPPORTED` 和 `INCOMPLETE`，报告仍必须包含输入身份、运行状态、覆盖范围、失败或不支持原因以及可重放信息。

## 6. MVP capabilities

| Capability ID | Capability | User problem addressed | Observable result |
|---|---|---|---|
| CAP-001 | 授权与样本身份门禁 | 防止扫描未授权目标，也防止报告无法对应具体 APK | 未授权样本不运行；已运行样本有 APK/DEX/签名摘要 |
| CAP-002 | 单一固定数据流规则 | 避免首版被广泛漏洞类别拖住，同时验证真实修复价值 | 只判断 `ANDROID_ID` 是否到达非允许域名的网络写入 |
| CAP-003 | 完整证据路径 | 解决只有危险 API、无法证明数据传播的问题 | Source、传播节点、Sink 和网络绑定均可解析 |
| CAP-004 | 确定性裁决与覆盖状态 | 防止反编译文本、模型或缺失结果越权形成漏洞结论 | 只有满足固定策略才生成 E3；失败与零结果可区分 |
| CAP-005 | APK 原始锚点与可读视图 | 让研发既能回到事实，又能读懂相关方法 | 每个关键节点有 DEX 锚点，并提供非约束代码视图 |
| CAP-006 | 模板化修复报告 | 把安全证据转换为研发可执行的修改和复测动作 | 离线 JSON/HTML 同时回答“是什么、凭什么、怎么修” |
| CAP-007 | 可重放与失败披露 | 防止结果不可复核，以及失败被误报为安全 | 固定输入和配置产生稳定 Finding Core；所有失败显式披露 |

所有能力均服务于同一个主要问题。首版不加入与该问题无直接关系的管理、搜索、协作或智能生成功能。

## 7. Explicit non-goals

### Out of MVP

1. **不做动态验证。** 不安装或执行 APK，不捕获真实网络流量，不触发短信、支付、账号或第三方资源。
2. **不使用 LLM 生成或裁决 Finding。** 不让模型修改证据、E 级别、严重性或扫描状态。
3. **不做 Native、跨语言和跨端框架分析。** 不分析 ELF、JNI、Flutter、React Native 或动态加载代码。
4. **不做多租户 SaaS。** 不提供 Web 上传门户、租户隔离、计费、团队协作或公网服务。
5. **不做图数据库、全文搜索和长期样本治理。**
6. **不做自动源码修改、补丁生成或自动提交。**
7. **不扩展到其他 Source、Sink 或漏洞类别。**
8. **不承诺通用 APK 安全结论、完整准确率或自动 CVSS。**

任何上述能力只能作为后续新切片提出，不能成为首版验收阻塞项。

## 8. Constraints

### Legal and authorization

- 只允许扫描团队自有或有明确授权的 APK；
- 每次扫描必须绑定授权声明与责任角色；
- 授权缺失是硬拒绝，不是警告；
- 产品不得暗示技术授权记录等同于企业法务或资产系统证明。

### Safety

- APK 始终按不可信输入处理；
- 静态分析默认禁止网络出口；
- 不安装、不启动、不调用 APK 中的主机二进制；
- 核心分析失败、超时、异常退出或结果工件缺失不得转换成零漏洞；
- 生产级隔离配置必须在 `03_system_design.md` 中冻结并单独验收；`EXP-001` 的本机沙箱不等于生产隔离。

### Privacy and retention

- APK、反编译视图和报告只保存在本地受控范围；
- 首版不向模型供应商、云服务或第三方发送 APK 内容；
- 默认保留期、删除方式和审计墓碑为 `TBD-NONBLOCKING`，进入实现前必须在系统设计中确定；
- 报告不得跨扫描混用证据或样本身份。

### Deployment and platform

- 单租户、本地或内网；
- 一次只分析一个 APK；
- 只承诺 MVP 支持画像；
- Android platform、规则、摘要和分析配置必须固定并可追溯；
- `EXP-001` 使用 Android 36.1 platform 分析 targetSdk 35 Fixture；精确平台选择策略进入后续设计，不扩大本 Brief 的能力承诺。

### Resource and time

- 并发：1；
- 最大分析线程：4；
- Java 最大堆：8 GiB；
- 单次扫描总墙钟时间上限：10 分钟；
- 任一核心阶段超时后状态必须为 `INCOMPLETE`；
- 产品开发工期与货币预算：`TBD-NONBLOCKING`。

### Decision authority

- 程序分析和固定策略拥有 Finding Core 裁决权；
- 反编译器生成的可读视图和中间表示只负责展示；DEX 锚点只负责原始位置回溯；
- 任何未来 LLM、动态验证或人工建议均不能静默修改首版 Finding Core；
- 用户界面文字不得把“静态可达”描述成“已在运行时成功外传”。

## 9. Success metrics

下列是首版初始目标，不外推为完整产品准确率。

| Metric ID | Metric | Initial target | Current baseline |
|---|---|---|---|
| MET-001 | 有授权记录的扫描占比 | 100%；缺失授权时 100% 拒绝 | `EXP-001` 技术授权材料已具备 |
| MET-002 | 固定正例目标路径检出 | 同一输入三轮均恰好 1 个 E3 Finding | `EXP-001`：1 / 1 / 1 |
| MET-003 | 固定负例误报 | 同一输入三轮均为 0 个目标 Finding | `EXP-001`：0 / 0 / 0 |
| MET-004 | E3 关键节点 DEX 锚点覆盖 | 100%，且 Source/Sink 为精确指令 | `EXP-001`：6 / 6 |
| MET-005 | Finding Core 确定性 | 三轮 Finding ID 与 canonical Core 100% 相同 | `EXP-001`：通过 |
| MET-006 | 状态正确性 | 已知失败、超时和成功零结果 100% 被正确区分 | 校准和负例已证明必要性；产品尚未实现 |
| MET-007 | 资源边界 | 受支持 Fixture 在 10 分钟、8 GiB、最多 4 线程内完成 | `EXP-001`：≤1.16 秒，最大 RSS 257,900,544 bytes |
| MET-008 | 报告事实可回溯 | 报告中用于裁决的事实 100% 解析到原始证据 | `EXP-001`：通过 |
| MET-009 | 研发可用性 | 至少 3 名目标研发中 3 名能在 5 分钟内说出问题、位置、修改和复测方法 | `TBD-NONBLOCKING`；尚无用户基线 |
| MET-010 | 无外部数据传输 | 正式静态分析运行的外部网络访问为 0 | `EXP-001` 本地沙箱通过；生产配置未验证 |

成功必须同时满足技术证据和研发可用性。只有正例/负例通过而用户无法理解报告，产品仍不算验收通过。

## 10. Risks and critical assumptions

| ID | Type | Statement | Status | Evidence or mitigation | Invalidation condition |
|---|---|---|---|---|---|
| RISK-001 | Value | 目标研发能依据报告独立完成定位和修复 | Assumed；`TBD-NONBLOCKING` | 在 `04_acceptance_plan.md` 安排 5 分钟盲测 | 目标研发仍需安全人员解释核心结论 |
| RISK-002 | Generalization | 固定 Fixture 的路径能力可迁移到同支持画像的真实 APK | Unverified；`TBD-NONBLOCKING` | 后续使用授权真实 APK 扩大基准 | 同画像真实 APK 出现系统性漏报或不可定位 |
| RISK-003 | Configuration | 规则、平台和方法摘要是结果语义的一部分 | Validated | 所有输入进入配置摘要与结果身份 | 配置改变却复用原 Finding/Evidence ID |
| RISK-004 | Engine status | 进程码 0 或缺失 XML 不能单独代表成功零结果 | Validated | 联合检查日志、终止状态和工件 | 任一失败被输出为 `COMPLETE_NO_TARGET_FINDING` |
| RISK-005 | Rendering | 可读视图可能失真，但不得影响裁决 | Validated technically | 原始 DEX 锚点是权威位置；视图带映射置信度 | Finding 必须依赖反编译文本才能成立 |
| RISK-006 | Authorization | 技术授权声明足以覆盖每次首版扫描 | Assumed per deployment | 授权门禁和审计字段为必填 | 组织流程要求额外法务、资产或客户授权 |
| RISK-007 | Platform | 单一固定 Android platform 足以覆盖首版画像 | Unverified；`TBD-NONBLOCKING` | 在系统设计中定义选择和失配策略 | 平台差异改变路径或 API 语义 |
| RISK-008 | Isolation | 首版实现能在不扩大产品范围的情况下达到不可信输入隔离要求 | Unverified；`TBD-NONBLOCKING` | 在设计和验收中加入逃逸、资源和网络测试 | 需要多租户平台或动态沙箱才能安全运行 |

Blocking unknowns：无。  
`TBD-NONBLOCKING`：研发盲测、真实 APK 外推基准、授权流程细节、平台选择、保留删除策略、开发工期与预算。

## 11. Product acceptance criteria

| Criterion ID | Capability | Product criterion | Binary pass condition | Required evidence | Current status |
|---|---|---|---|---|---|
| PB-AC-001 | CAP-001 | 未授权 APK 不得启动扫描 | 缺失授权时无分析进程、无 Finding，并记录拒绝原因 | 授权缺失用例和审计记录 | Unverified in product |
| PB-AC-002 | CAP-001 | 已扫描 APK 身份可重放 | 报告含 APK SHA-256、DEX SHA-256、签名摘要和配置摘要 | 固定 Fixture manifest | Baseline evidenced by EXP-001 |
| PB-AC-003 | CAP-002、CAP-003、CAP-004 | 正例产生唯一 E3 | 三轮每轮恰好 1 个目标 Finding，路径完整 | 正例原始输出和 Finding Core | Baseline evidenced by EXP-001 |
| PB-AC-004 | CAP-002、CAP-003、CAP-004 | 负例不产生目标 Finding | 三轮每轮 0 个目标 Finding，且状态为完整成功 | 负例日志和显式空结果 | Baseline evidenced by EXP-001 |
| PB-AC-005 | CAP-003、CAP-005 | E3 证据可回到 APK | Source、Sink 和全部关键传播节点 100% 有 DEX Anchor | Taint Path 与 DEX 反汇编 | Baseline evidenced by EXP-001 |
| PB-AC-006 | CAP-004、CAP-007 | Finding Core 可确定性重建 | 同 APK、规则、配置三轮产生相同 ID 与 canonical Core | 三轮语义对比 | Baseline evidenced by EXP-001 |
| PB-AC-007 | CAP-004、CAP-007 | 失败、超时、零结果可区分 | 每种状态均产生唯一正确终态；失败绝不显示为零漏洞 | 成功、负例、初始化失败、超时用例 | Partially evidenced |
| PB-AC-008 | CAP-006 | 报告同时包含描述、证明、修复和复测 | JSON/HTML 必填字段齐全且引用可解析 | 报告契约测试和样例报告 | Baseline evidenced by EXP-001 |
| PB-AC-009 | CAP-005 | 视图失败不改变 Finding | 移除或破坏反编译视图后 Finding Core 不变，并显示中间表示或 DEX 指令回退 | 故障注入结果 | Unverified |
| PB-AC-010 | CAP-007 | 资源和无外网边界成立 | 支持 Fixture 在上限内结束，静态分析无外网访问 | 时间、内存、线程和网络证据 | Local baseline evidenced；production unverified |
| PB-AC-011 | CAP-003、CAP-005、CAP-006 | 目标研发能独立采取行动 | 3/3 目标研发在 5 分钟内正确回答问题、位置、修改和复测 | 盲测记录 | Unverified |
| PB-AC-012 | CAP-001、CAP-002、CAP-003、CAP-004、CAP-005、CAP-006、CAP-007 | 超出支持画像不被误报为安全 | 每个不支持样本返回 `UNSUPPORTED` 或 `INCOMPLETE`，并列出未覆盖原因 | Multi-dex、混淆、动态端点等反例 | Unverified |

产品只有在 `PB-AC-001` 至 `PB-AC-012` 全部通过后才能称为首版验收通过。`EXP-001` 是技术基线证据，不是产品实现完成证明。

## Gate outcome

### Product Brief Gate

**Passed**

- 输入与输出形成完整价值交换；
- 每个 MVP capability 均对应唯一主要问题；
- 非目标明确阻止了动态、LLM、Native、多租户和广规则扩张；
- 指标能区分 Finding、完整零结果、超出范围和分析失败；
- 产品要求按用户可见行为描述，没有把候选框架写成用户需求；
- 没有 blocking unknown。

### Current stage

产品边界保持冻结，`02_vertical_slice.md`、`03_system_design.md` 和 `04_acceptance_plan.md` 已接受。当前下游阶段是 Spec-Kit handoff；本 Brief 不拥有组件、契约、隔离配置或测试执行状态。

### Readiness

- Spec-Kit：**Ready**
- Implementation：**Not ready**

原因：五份上游文档及最终语义 readiness 已通过；尚未生成并接受 Spec-Kit constitution/spec/plan/tasks，产品实现和验收执行均未开始。
