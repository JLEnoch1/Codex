# Decision Log

本文件只追加决策历史。当前需求以各自 owning document 为准，不在此重复全文。

## DEC-001 — 2026-07-24

Status: accepted

### Decision

接受“授权 APK 的设备标识到非允许网络域名”作为首个产品切片，并冻结以下产品边界：

- 单租户、本地或受控内网；
- 单个明确授权 APK；
- 单 DEX、未混淆、固定资源上限；
- 只支持一个 `ANDROID_ID → 非允许域名网络写入` 规则；
- 输出确定性 E3、DEX 锚点、完整 Source–Sink、可读视图和 JSON/HTML 模板修复报告；
- 动态验证、LLM、Native、多租户 SaaS、图/搜索和自动修复全部延后。

据此创建并接受 `01_product_brief.md`。

### Context

此前三份宽范围文档同时包含静态分析、动态沙箱、Native、LLM、多租户、运维和报告，缺少首个可执行闭环。`00_idea_brief.md` 把最便宜证伪冻结为 `EXP-001`，用户随后明确接受该首个切片。

### Options considered

1. 继续扩写覆盖完整产品的验收与架构文档；
2. 直接进入 Spec-Kit 或实现；
3. 在 `EXP-001` 后冻结一个规则的单租户本地 MVP；
4. 停留在研究阶段，不形成产品候选。

选择方案 3。

### Evidence

- `EXP-001` 正例三轮：1 / 1 / 1；
- `EXP-001` 负例三轮：0 / 0 / 0；
- 6 / 6 路径节点具有精确 DEX 指令锚点；
- 三轮 Finding Core 相同；
- 单轮不超过 1.16 秒，最大 RSS 不超过 257,900,544 bytes；
- 授权、源码 commit、APK/DEX hash、签名身份和原始运行证据完整；
- 用户于 2026-07-24 明确接受该首个切片并要求创建 `01_product_brief.md`。

证据入口：`EXP-001/EXP-001-report.md`。

### Consequences

- FlowDroid/Soot 和 JADX 只保留为固定场景的暂定技术基线，产品要求保持实现中立；
- 所有首版能力必须能被同一个端到端场景执行；
- 后续能力不得进入首版验收；
- 下一份文档只能是 `02_vertical_slice.md`；
- 当前仍不能进入系统设计、Spec-Kit 或实现。

### Invalidation condition

出现任一情况需重新打开本决策：

- 目标研发盲测证明报告不能支持独立修复；
- 同支持画像的授权真实 APK 系统性漏报、误报或无法锚定；
- 单租户本地部署无法满足不可信输入的安全边界；
- 一个规则无法形成对用户有意义的可演示闭环；
- 新的法律、授权或数据边界要求使当前输入范围不可接受。

### Documents affected

- `00_idea_brief.md`：实验状态和 Gate 状态更新；
- `01_product_brief.md`：新建并成为产品边界唯一 owner；
- `EXP-001/decision-log.md`：保留实验内部技术决策，不被本条替代；
- 原三份宽范围产品、架构和验收文档：降为历史研究输入，不再拥有当前 MVP 边界。

## DEC-002 — 2026-07-24

Status: proposed

### Decision

提议把 `SCN-001` 作为已接受产品边界的唯一首版端到端行为：

- 用户通过本地 CLI 提交一个 APK、授权声明、显式允许域名列表、固定扫描 profile 和空输出目录；
- 授权或必要参数不合格时在扫描创建前拒绝，不伪造扫描终态；
- 请求接受后只能得到 `COMPLETE_FINDINGS`、`COMPLETE_NO_TARGET_FINDING`、`UNSUPPORTED` 或 `INCOMPLETE`；
- 主成功流必须贯穿 APK 身份、授权、支持画像、隔离静态分析、完整性判断、DEX 证据、确定性 E3、非权威可读视图和离线 JSON/HTML 报告；
- 完整零目标结果必须有显式分析完成证据；进程码 0 或缺失结果文件不能单独表示成功；
- `UNSUPPORTED` 和 `INCOMPLETE` 的 Finding 数为未知 `null`，不得伪装为 `0`；
- 环境、分析和产品内部失败必须具有不同的 failure class 与 reason code；
- 可读视图失败允许降级，但不得改变 Finding Core；
- 动态、LLM、Native、多租户和其他规则继续延后。

该提议记录在 `02_vertical_slice.md`，待产品负责人确认后生效。

### Context

`DEC-001` 已冻结产品边界，但还没有把用户动作、观察点、失败语义和输出状态串成一个可执行场景。`EXP-001` 同时证明了两个容易造成错误结论的边界：分析器可能在致命错误时返回进程码 0；成功零结果可能没有 XML。因此首个场景必须把“请求拒绝”“完整零目标结果”“不支持”和“扫描失败”显式区分。

### Options considered

1. 只定义正例报告生成的 happy path；
2. 定义一个主成功流，并在同一场景中冻结负例、拒绝、失败、降级和可观察输出；
3. 同时定义动态验证、LLM、Native 和多租户的完整场景集；
4. 在系统设计中再隐式决定 CLI 状态和失败行为。

提议方案 2。方案 1 无法阻止失败被误报为零漏洞；方案 3 重新扩大首版范围；方案 4 会把产品行为错误地下放为实现细节。

### Evidence

- `EXP-001` 正例三轮均为一个稳定 E3 Finding；
- `EXP-001` 负例三轮均有显式成功零结果日志，但没有结果 XML；
- 校准运行证明分析器出现致命错误时仍可能返回进程码 0；
- 正例 Finding 的 6 个关键节点均有精确 DEX 指令锚点；
- 移除运行遥测后 Finding Core 三轮稳定；
- `01_product_brief.md` 要求失败、超时、零结果和不支持状态可区分。

证据入口：`EXP-001/EXP-001-report.md`。

### Consequences

- `03_system_design.md` 必须把 `SCN-001-S01` 至 `SCN-001-S11` 的 `RESP-*` 映射到组件、信任边界和版本化数据契约；
- `04_acceptance_plan.md` 必须把 `VS-AC-001` 至 `VS-AC-018` 映射到精确 Fixture、执行方法、Evidence、Pass condition 和 Status；
- CLI 退出码和终态具有不同语义：退出码 0 表示操作完整，不表示 APK 安全；
- 最低状态报告不能依赖非权威可读视图；
- 当前仍不能进入 Spec-Kit 或实现。

### Invalidation condition

出现任一情况需重新打开本提议：

- 目标部署的 CLI 调用方不能使用终态和退出码组合；
- 合规要求规定授权校验必须由远程权威系统完成；
- 生产隔离无法在单租户本地边界内安全分析不可信 APK；
- 支持画像无法在分析前或分析中可靠识别，导致 `UNSUPPORTED` 与 `INCOMPLETE` 无法区分；
- 用户盲测证明当前离线报告和回退视图无法支持独立修复。

### Documents affected

- `02_vertical_slice.md`：新建，成为 `SCN-001` 行为、状态和可观察输出的唯一 owner；
- `01_product_brief.md`：继续拥有产品边界，不复制场景步骤；
- `03_system_design.md`：待 `DEC-002` 接受后创建；
- `04_acceptance_plan.md`：待后续创建并拥有 Fixture 与执行矩阵。

## DEC-003 — 2026-07-24

Status: accepted

### Decision

接受 `DEC-002` 提议和 `02_vertical_slice.md` 中的 `SCN-001`：

- 请求拒绝与扫描终态分离；
- 已接受扫描只能得到四个互斥终态；
- 完整零目标结果必须具有显式完成证据；
- `UNSUPPORTED`/`INCOMPLETE` 的 Finding 数为 `null`；
- 环境、分析和产品内部失败可区分；
- 可读视图失败不得改变 Finding Core；
- `VS-AC-001` 至 `VS-AC-018` 成为下游设计和验收的固定输入。

### Context

产品负责人于 2026-07-24 明确回复“确认，创建 `03_system_design.md`”。该确认使 Vertical Slice Gate 通过，并授权进入仅支撑 `SCN-001` 的系统设计。

### Options considered

1. 接受当前场景；
2. 修改状态或退出码后再接受；
3. 退回 Product Brief；
4. 未确认便直接设计。

选择方案 1。

### Evidence

- `02_vertical_slice.md` 文档契约自检通过；
- 11 个主流程步骤均有待设计责任；
- 正/负例使用真实可重放 Fixture；
- 环境失败与产品失败可区分；
- 18 条 Given/When/Then 覆盖全部 `CAP-*` 和 `PB-AC-*`；
- 用户明确确认。

### Consequences

- `02_vertical_slice.md` 状态改为 Accepted，Vertical Slice Gate 改为 Passed；
- 可以创建 `03_system_design.md`；
- 系统设计不得静默更改场景状态、退出码或 Finding 语义；
- Spec-Kit 和实现仍不可开始。

### Invalidation condition

- 产品负责人明确修改已接受场景；
- 实现证据证明状态或失败语义无法满足安全边界；
- 授权或部署边界发生产品级变化。

### Documents affected

- `02_vertical_slice.md`：状态和 Gate 更新；
- `03_system_design.md`：获准创建；
- `decision_log.md`：本条追加接受记录，不改写 `DEC-002` 历史。

## DEC-004 — 2026-07-24

Status: proposed

### Decision

提议采用 `03_system_design.md` 的最小本地架构：

- 一个受信任本地协调进程中的模块化责任；
- 静态分析和可读视图分别作为一次性 rootless OCI 隔离任务；
- FlowDroid/Soot 2.15.1、固定 StubDroid 摘要、平台、规则和 JADX 1.5.5 只作为 `SCN-001` 的 digest-pinned 技术基线；
- Evidence/Decision Kernel 单独拥有 E3 和稳定身份；
- 本地 manifest-indexed bundle 是唯一权威存储；
- JSON 版本化契约跨越全部组件边界；
- 不提供通用引擎插件兼容承诺；替换引擎必须提供 capability manifest 并重跑全部场景验收；
- 生产参考隔离冻结 rootless、cgroup v2、无网络、全 capabilities 丢弃、no-new-privileges、只读根、版本化 seccomp、白名单挂载和逃逸测试标准；
- 不引入数据库、对象存储、队列、Web、多租户、动态、Native 或 LLM。

### Context

原宽范围架构存在首版组件过多、双权威存储、引擎语义兼容未定义和隔离配置不可验收的问题。`SCN-001` 已接受，允许用可追踪的最小组件重新设计。

### Options considered

1. 沿用中央编排、PostgreSQL、对象存储、多 Worker 和插件化架构；
2. 单宿主进程直接运行所有工具；
3. 本地协调器 + 一次性隔离任务 + 单一结果包；
4. 直接使用 VM/Firecracker 和远程服务。

提议方案 3。方案 1 超出切片；方案 2 不能接受不可信 APK/解析器风险；方案 4 在单租户静态 MVP 中成本与证据不足。

### Evidence

- `EXP-001` 固定正例 1/1/1、负例 0/0/0；
- 6/6 关键节点有精确 DEX Anchor；
- 稳定 Finding Core 排除运行遥测；
- FlowDroid 致命错误可返回 0，成功零结果可没有 XML；
- StubDroid 摘要是路径成立的必要配置；
- JADX 从 Finding Core 移除后结论不变；
- `EXP-001` 明确披露 macOS `sandbox-exec` 不是生产隔离。

### Consequences

- `03_system_design.md` 成为组件、契约、隔离、状态和技术选择的唯一 owner；
- `04_acceptance_plan.md` 必须验证 19 个数据契约、13 个质量属性、18 个场景标准和生产隔离标准；
- 生产实现必须生成 image/seccomp digest 和逃逸测试证据；
- 任何第二引擎都构成新设计决策，而不是“换 Adapter”；
- 当前仍不能进入 Spec-Kit 或实现。

### Invalidation condition

- rootless OCI 不能通过隔离/逃逸测试；
- 真实支持画像 APK 使固定引擎无法满足准确性、资源或锚点要求；
- 本地单用户边界变成远程、多用户或多租户；
- 组织要求产品内自动保留/删除或双存储；
- JSON 文件契约无法满足经证明的数据量或互操作需求。

### Documents affected

- `03_system_design.md`：新建，等待产品负责人接受；
- `02_vertical_slice.md`：保持场景行为，不复制设计；
- `04_acceptance_plan.md`：接受 `DEC-004` 后创建；
- 原宽范围架构文档：继续作为历史研究输入，不再拥有当前设计。

## DEC-005 — 2026-07-24

Status: accepted

### Decision

接受 `DEC-004` 提议和 `03_system_design.md` 中 `DES-001` 至 `DES-010` 的最小本地系统设计。

### Context

产品负责人于 2026-07-24 直接要求创建 `04_acceptance_plan.md`。该请求视为接受上一阶段系统设计，并授权进入“先定义证明、再实现”阶段。

### Options considered

1. 接受系统设计并创建统一验收计划；
2. 不确认设计便编写测试；
3. 回到宽范围架构；
4. 直接进入实现。

选择方案 1。

### Evidence

- 7 个组件全部追踪到 `SCN-001` 或质量属性；
- 19 个跨边界契约均有 producer、consumer、必填字段和版本失败规则；
- 11 个场景步骤与 11 个 `RESP-*` 均有唯一责任映射；
- 四个扫描终态、失败分类、恢复和单一权威结果包已冻结；
- 授权、网络、capabilities、seccomp、挂载、凭据、隐私和 destructive-action 边界显式；
- 17 个 JSON 示例通过解析审计；
- 阻塞未知项为零。

### Consequences

- `03_system_design.md` 状态改为 Accepted，System Design Gate 改为 Passed；
- 可以创建 `04_acceptance_plan.md`；
- 验收计划必须覆盖 12 个 `PB-AC-*`、18 个 `VS-AC-*`、13 个 `QA-*` 和 19 个 `DC-*`；
- 未执行测试不得标记为通过，`EXP-001` 只能作为产品前基线；
- 当前仍不能直接实现或进入 Spec-Kit。

### Invalidation condition

- 产品负责人修改已接受场景或产品边界；
- rootless OCI 隔离设计无法形成可执行验证；
- 数据契约无法被测试工具无歧义消费；
- 验收设计发现四终态或责任边界存在不可测试冲突。

### Documents affected

- `03_system_design.md`：状态和 Gate 更新；
- `04_acceptance_plan.md`：获准创建；
- `decision_log.md`：本条追加接受记录，不改写 `DEC-004` 历史。

## DEC-006 — 2026-07-24

Status: proposed

### Decision

提议接受 `04_acceptance_plan.md` 作为首个垂直切片的统一验收契约。

该计划冻结：

- `ENV-REF-LINUX` 为产品放行的唯一正式运行环境，现有 macOS `EXP-001` 只作基线；
- 12 个产品标准、18 个场景标准、13 个质量属性和 19 个数据契约的 62 项唯一追踪矩阵；
- `PLANNED`、`PASS`、`FAIL`、`BLOCKED`、`NOT_APPLICABLE` 状态语义；
- 团队生成/明确授权 Fixture、分层测试、稳定命令接口、证据目录、保留规则及入口/出口/停止条件；
- 文档接受与产品候选通过相互独立：接受计划不代表任何尚未执行的测试通过。

### Context

System Design 已于 `DEC-005` 接受。下一步需要在实现前明确每项产品、场景、质量和契约要求由什么环境、Fixture、测试及原始证据证明，避免直接从架构跳到实现或继续扩张范围。

### Options considered

1. 采用覆盖全部 62 项 Criterion 的单一验收契约；
2. 继续维护产品、场景和架构中的分散用例；
3. 只验收正例和负例 happy path；
4. 把动态分析、LLM、Native 和多租户一并纳入。

选择方案 1。方案 2 无法形成唯一放行真相；方案 3 不足以证明失败披露和隔离；方案 4 会破坏已接受的垂直切片边界。

### Evidence

- 12 个 `PB-AC-*`、18 个 `VS-AC-*`、13 个 `QA-*` 和 19 个 `DC-*` 均在统一矩阵中出现一次；
- 每个 Criterion 都有 Verification、Fixture、Evidence、二元 Pass condition 和当前 Status；
- 功能、契约、集成、端到端、安全、运维、许可证和可用性检查均有稳定 Test ID；
- 正常成功、预期拒绝/失败和环境失败具有不同记录语义；
- `EXP-001` 明确不具有产品放行权；
- 未执行的正式验收项均标为 `PLANNED`，未把文档陈述当作证据。

### Consequences

- 在本提议被产品负责人接受前，Acceptance Plan Gate 为 `Ready for review`；
- 接受后，该 Gate 转为 `Passed`，可以执行最终 semantic readiness review；
- 只有最终 readiness review 通过后，才可生成 Spec-Kit prompts；
- 产品实现和产品放行仍分别为 `Not ready` 与 `Not started`，直到其各自入口和出口条件成立；
- 实现必须提供等价于计划中 `make acceptance-*` 的稳定、离线、可留证接口；
- 测试便利不得改变四终态、组件决策权、数据契约或安全边界。

### Invalidation condition

- 已接受的产品或垂直切片范围发生变化；
- 正式环境无法执行 rootless OCI、cgroup v2、LSM、seccomp 和宿主侧网络/资源观测；
- 任何 Criterion 无法形成二元、可重放的独立证据；
- 新约束要求远程用户、多租户、动态 APK 执行或产品内自动删除；
- 真实实现证明某个已冻结契约或终态语义互相冲突。

### Documents affected

- `04_acceptance_plan.md`：新建，等待产品负责人接受；
- `00_idea_brief.md`、`01_product_brief.md`、`02_vertical_slice.md`、`03_system_design.md`：保持已接受的上游语义；
- `decision_log.md`：记录提议，不提前标记接受；
- Spec-Kit prompts：尚不创建。

## DEC-007 — 2026-07-24

Status: accepted

### Decision

接受 `DEC-006` 提议及 `04_acceptance_plan.md`，Acceptance Plan Gate 转为 `Passed`。

最终 readiness gate 同时通过，项目可以交接到 Spec-Kit。该接受只确认“验收方法完整且可执行”，不表示产品实现存在，也不表示任一 `PLANNED` 测试已经通过。

### Context

产品负责人于 2026-07-24 明确回复“确认”。按照阶段门规则，需要登记接受、验证五份文档的结构和跨文档语义链路，并区分 Spec-Kit readiness、Implementation readiness 与 Product acceptance。

### Options considered

1. 接受验收计划，执行最终 readiness，并进入 Spec-Kit handoff；
2. 接受验收计划并直接开始实现；
3. 把文档接受误当作产品候选通过；
4. 继续扩写第六份上游设计文档。

选择方案 1。方案 2 绕过 Spec-Kit traceability；方案 3 缺少运行证据；方案 4 违反最小文档集。

### Evidence

- `check_readiness.py outputs` 返回 `STRUCTURALLY READY`；只有五份文档中已声明的非阻塞未知项 warning；
- Product capability 与 Vertical Slice capability 集合无差异；
- 11 个 `SCN-001-S*` 步骤和 11 个 `RESP-*` 在 Vertical Slice 与 System Design 间无差异；
- 7 个组件全部有场景或质量追踪，19 个跨边界契约全部进入契约目录；
- 12 个 `PB-AC-*`、18 个 `VS-AC-*`、13 个 `QA-*` 和 19 个 `DC-*` 在验收矩阵中各出现一次，共 62 项；
- 授权、非目标、网络、能力、挂载、凭据、证据完整性和停止条件均显式；
- 六份允许的上游文件中不存在阻塞未知标记。

### Consequences

- `04_acceptance_plan.md` 状态改为 Accepted，Gate 改为 Passed；
- 五份上游文档进入冻结状态，除非新证据或已接受变更使 owning decision 失效；
- Spec-Kit 状态改为 `Ready`；
- Implementation 仍为 `Not ready`，Product acceptance execution 仍为 `Not started`；
- 下一动作唯一化为按 prompt pack 顺序执行 Constitution；不得跳过 Specify、Plan、Tasks 和 Analyze；
- `EXP-001` 仍只是 baseline，62 项正式 Criterion 仍保持 `PLANNED`。

### Invalidation condition

- Spec-Kit 生成过程发现产品、场景、设计或验收间存在关键冲突；
- 产品负责人改变首个垂直切片、部署模式或安全边界；
- 新证据推翻 FlowDroid/Soot、JADX 或 rootless OCI 的已接受前提；
- 任一非阻塞未知变成无法在实现计划中安全解决的阻塞项。

### Documents affected

- `00_idea_brief.md`：Gate 状态同步；
- `01_product_brief.md`：当前阶段改为 Spec-Kit handoff；
- `02_vertical_slice.md`：下游 readiness 状态同步；
- `03_system_design.md`：Acceptance Plan 和 Spec-Kit 状态同步；
- `04_acceptance_plan.md`：状态与 Gate 改为 Accepted/Passed；
- Spec-Kit prompts：具备生成条件，但本接受记录本身不创建实现文件。
