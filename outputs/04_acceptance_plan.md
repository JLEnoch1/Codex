# 04 Acceptance Plan：授权 APK Source–Sink 垂直切片

Status: **Accepted**  
Date: 2026-07-24  
Accepted: 2026-07-24  
Owner: Product owner（范围与放行）、QA owner（执行与证据）、Product security owner（隔离与报告安全）  
Decision: `DEC-007`（accepted；接受 `DEC-006`）  
Accepted upstream: `00_idea_brief.md`、`01_product_brief.md`、`02_vertical_slice.md`、`03_system_design.md`  
Scope: 只验收已冻结的单租户本地 CLI 垂直切片；不验收动态分析、LLM、Native、图数据库、自动修复、多租户 SaaS。

本文定义“怎样证明产品符合要求”，不把设计陈述、测试代码存在或 `EXP-001` 基线本身当作产品通过证据。当前尚无可验收实现，所有正式验收项均为 `PLANNED`。

## 1. Test strategy and environments

### 1.1 Strategy

验收采用“由低到高、失败优先、证据先行”的分层策略：

1. 单元测试证明纯函数、状态机、规范化和安全输出；
2. 契约测试逐一证明 `DC-001` 至 `DC-019` 的正例、缺字段、未知版本和大小边界；
3. 集成测试证明组件间唯一责任、失败传播和 manifest-last 发布；
4. 端到端测试从真实 CLI 入口证明 18 个场景和 12 个产品标准；
5. 安全测试在宿主侧观察网络、挂载、权限、资源和离线 HTML 行为；
6. 运维测试证明中断恢复、并发互斥、重放稳定性、审计与供应链身份；
7. 可用性测试由 3 名未参与设计的 Android 研发独立完成。

以下规则适用于所有测试：

- 只有原始输出、宿主观测、哈希、签名、结构化断言和人工记录可作为证据；本文及其他需求文档不能作为通过证据；
- 每次执行使用新的空目录和唯一 `run_id`，不得覆盖输入或既有结果；
- 正常成功、预期拒绝/失败、测试环境失败必须分别记录；
- 无法完成验证时标记 `BLOCKED`，不得以推断或历史基线替代；
- 所有网络下载、工具更新和容器镜像拉取必须在验收前完成；正式验收阶段离线；
- `EXP-001` 只为测试期望值和 Fixture 身份提供产品前基线，不升级任何 `PLANNED` 状态。

### 1.2 Status vocabulary

| Status | Meaning |
|---|---|
| `PLANNED` | 测试和通过条件已定义，但尚未针对产品候选构建执行 |
| `PASS` | 指定验证已执行，证据完整且所有通过条件成立 |
| `FAIL` | 验证已执行，至少一个通过条件不成立 |
| `BLOCKED` | 因环境、Fixture、授权或工具问题无法得出产品结论 |
| `NOT_APPLICABLE` | 仅在范围正式变更并由产品负责人记录理由后使用 |

`PASS`、`FAIL` 和 `BLOCKED` 必须写入实际 `run_id`、执行时间、构建摘要和证据路径。不得使用 `PARTIAL PASS`；一个 Criterion 的任一必要子检查失败或被阻塞，该 Criterion 就不能是 `PASS`。

### 1.3 Environments

| Environment | Purpose | Frozen controls | Acceptance authority |
|---|---|---|---|
| `ENV-BASELINE-EXP001` | 复用现有 macOS 实验，校验期望哈希、路径和报告内容 | 现有 `outputs/EXP-001`；不改写 | 仅 baseline，无产品放行权 |
| `ENV-UNIT` | 单元与纯契约测试 | 无 APK 执行、无外网、临时目录、固定 locale/timezone/seed | 可证明对应单元/契约子项 |
| `ENV-REF-LINUX` | 正式集成、E2E、安全和运维验收 | 单租户 Linux x86_64、cgroup v2、rootless Podman/OCI、enforcing LSM、离线、冻结 digest | 产品放行的唯一运行环境 |
| `ENV-REPORT` | HTML/JSON 报告安全与可用性 | 离线 Chromium/Playwright、宿主网络观测、全新浏览器 profile | 报告安全与可用性 |
| `ENV-UX` | 目标研发盲测 | 与设计隔离的会话、统一题目、5 分钟计时、无口头提示 | `QA-009` 和用户价值 |

`ENV-REF-LINUX` 的精确发行版、kernel、rootless runtime、LSM policy、容器镜像、seccomp、JDK、FlowDroid/Soot、StubDroid、Android platform、JADX 和规则摘要必须在执行前写入 `environment.json` 并以不可变 digest 标识。选择这些精确构建值是执行前任务，不改变本计划的通过语义。

### 1.4 Roles and separation

| Role | Responsibility |
|---|---|
| `OWN-QA` | 管理 run、执行功能测试、验证矩阵、签署最终汇总 |
| `OWN-ANALYSIS` | 提供分析器、adapter 和故障注入构建；不得自签相关通过项 |
| `OWN-PLATFORM` | 构建离线 OCI、冻结 digests、提供 cgroup/LSM/seccomp 和宿主遥测 |
| `OWN-SEC` | 独立执行隔离、恶意输入、报告安全和供应链检查 |
| `OWN-PRODUCT` | 确认范围、主持盲测、接受或拒绝产品候选 |
| `OWN-LEGAL` | 完成第三方许可证、NOTICE、分发方式和源码义务审查 |

## 2. Requirement-to-evidence matrix

矩阵中的证据路径均相对于 `outputs/acceptance-runs/<run-id>/`。同一 Criterion 可以引用多个必要子检查；只有这些子检查全部通过，Criterion 才能更新为 `PASS`。

### 2.1 Product criteria

| Criterion ID | Source | Verification | Fixture | Evidence | Pass condition | Status |
|---|---|---|---|---|---|---|
| `PB-AC-001` | Product Brief §11 | `E2E-003`、`E2E-004` | `FX-003`、`FX-004` | `e2e/auth-reject/`、`operational/audit/events.jsonl` | 两类无效授权均退出 2；无 `scan_id`、核心分析进程或 Finding；拒绝原因正确 | `PLANNED` |
| `PB-AC-002` | Product Brief §11 | `E2E-017` | `FX-001` | `e2e/identity/`、`fixtures/fixture-manifest.json` | 实际 APK/DEX/签名/profile/allowlist 摘要与报告和 manifest 逐项一致 | `PLANNED` |
| `PB-AC-003` | Product Brief §11 | `E2E-001` | `FX-001` | `e2e/positive/run-{1,2,3}/`、`final/semantic-diff.json` | 三轮各恰好 1 个目标 E3，Source–Sink 路径完整，稳定身份相同 | `PLANNED` |
| `PB-AC-004` | Product Brief §11 | `E2E-002`、`E2E-014` | `FX-002`、`FX-009` | `e2e/negative/`、`e2e/allowed-endpoint/` | 三轮负例及允许端点均完整成功、目标 Finding 为 0，且不声称 APK 安全 | `PLANNED` |
| `PB-AC-005` | Product Brief §11 | `E2E-017` | `FX-001` | `e2e/identity/anchor-resolution.json` | 6/6 关键节点解析至同一 APK/DEX 的 method 与精确 code-unit offset | `PLANNED` |
| `PB-AC-006` | Product Brief §11 | `E2E-001`、`OPT-004` | `FX-001` | `e2e/positive/`、`operational/rerun-stability.json` | 三轮 Path/Evidence/Finding ID 及 canonical Core 字节相同，run/scan 身份不同 | `PLANNED` |
| `PB-AC-007` | Product Brief §11 | `E2E-008`–`E2E-011`、`E2E-015` | `FX-006`、`FX-007`、`FX-010` | `e2e/outcomes/` | 每个用例恰有一个预期终态；失败/超时为 `null`，绝不发布为 0 Finding | `PLANNED` |
| `PB-AC-008` | Product Brief §11 | `E2E-016` | `FX-001` | `e2e/report/report-contract.json`、`e2e/report/report.html` | JSON/HTML 都含描述、证明、位置、修复、复测、限制；所有引用可解析 | `PLANNED` |
| `PB-AC-009` | Product Brief §11 | `E2E-012` | `FX-008` | `e2e/view-failure/` | 视图失败前后 Finding Core 逐字节相同；有降级原因和经验证的回退视图 | `PLANNED` |
| `PB-AC-010` | Product Brief §11 | `E2E-013`、`SEC-002`、`SEC-005` | `FX-001`、`FX-SEC-002`、`FX-SEC-004` | `e2e/resource/`、`security/network/`、`security/resource/` | 支持 Fixture 在 600 秒、4 CPU、8 GiB heap、10 GiB Worker、256 PID 内结束；外部包为 0 | `PLANNED` |
| `PB-AC-011` | Product Brief §11 | `UX-001` | `FX-001` 报告、3 名目标研发 | `usability/session-{1,2,3}/` | 3/3 在 5 分钟内独立答对问题、Source/Sink 位置、修改行为和复测条件 | `PLANNED` |
| `PB-AC-012` | Product Brief §11 | `E2E-007` | `FX-005-A`–`FX-005-E` | `e2e/unsupported/` | 每个不支持或不确定样本均为 `UNSUPPORTED` 或 `INCOMPLETE`、count `null`、原因完整，无安全结论 | `PLANNED` |

### 2.2 Vertical Slice criteria

| Criterion ID | Source | Verification | Fixture | Evidence | Pass condition | Status |
|---|---|---|---|---|---|---|
| `VS-AC-001` | Vertical Slice §9 | `E2E-001` | `FX-001` | `e2e/positive/` | 三轮均退出 0、`COMPLETE_FINDINGS`、恰好 1 个 E3，稳定语义身份一致 | `PLANNED` |
| `VS-AC-002` | Vertical Slice §9 | `E2E-017` | `FX-001` | `e2e/identity/` | 身份字段齐全；6/6 锚点及端点绑定引用全部解析 | `PLANNED` |
| `VS-AC-003` | Vertical Slice §9 | `E2E-016` | `FX-001` | `e2e/report/` | JSON/HTML 可离线回答问题、证据、位置、修复和复测；明确 `runtime_confirmed=false` | `PLANNED` |
| `VS-AC-004` | Vertical Slice §9 | `E2E-002` | `FX-002` | `e2e/negative/` | 三轮均退出 0、完整零结果、有 completion proof，且只陈述该规则未发现 | `PLANNED` |
| `VS-AC-005` | Vertical Slice §9 | `E2E-003` | `FX-003` | `e2e/auth-reject/no-auth/` | 退出 2、`AUTH_REQUIRED`；无 scan ID、分析进程或 Finding | `PLANNED` |
| `VS-AC-006` | Vertical Slice §9 | `E2E-004` | `FX-004` | `e2e/auth-reject/hash-mismatch/` | 退出 2、`AUTH_ARTIFACT_MISMATCH`；记录实际 hash，无核心分析进程 | `PLANNED` |
| `VS-AC-007` | Vertical Slice §9 | `E2E-005` | 缺失/歧义 allowlist | `e2e/input-reject/allowlist/` | 退出 2、`INPUT_ALLOWLIST_REQUIRED`；不将缺失解释为显式空列表 | `PLANNED` |
| `VS-AC-008` | Vertical Slice §9 | `E2E-006` | 非空输出目录 | `e2e/input-reject/output/` | 退出 2、`INPUT_OUTPUT_NOT_EMPTY`；既有文件逐字节不变 | `PLANNED` |
| `VS-AC-009` | Vertical Slice §9 | `E2E-007` | `FX-005-A`（固定 `FX-005-UNSUPPORTED`） | `e2e/unsupported/canonical/` | 退出 3、`UNSUPPORTED`、count `null`、至少一个 `SUPPORT_*` 原因、无安全结论 | `PLANNED` |
| `VS-AC-010` | Vertical Slice §9 | `E2E-008` | `FX-006-A` | `e2e/outcomes/fatal-exit-zero/` | 退出 4、`INCOMPLETE`、`ANALYSIS`、`ANALYZER_FATAL_LOG`、count `null` | `PLANNED` |
| `VS-AC-011` | Vertical Slice §9 | `E2E-009` | `FX-006-B` 变体 | `e2e/outcomes/result-missing/` | 有可信零结果标记者完整为 0；无标记者 `INCOMPLETE / ANALYZER_RESULT_MISSING`、count `null` | `PLANNED` |
| `VS-AC-012` | Vertical Slice §9 | `E2E-010` | `FX-007` | `e2e/outcomes/timeout/` | 到期后进程树被终止；退出 4、`INCOMPLETE / ANALYZER_TIMEOUT`，无 Finding | `PLANNED` |
| `VS-AC-013` | Vertical Slice §9 | `E2E-011` | 环境故障、产品校验故障 | `e2e/outcomes/failure-class/` | 分别唯一分类为 `ENVIRONMENT` 和 `PRODUCT_INTERNAL`，reason code 不同 | `PLANNED` |
| `VS-AC-014` | Vertical Slice §9 | `E2E-012` | `FX-008` | `e2e/view-failure/` | 仍为 `COMPLETE_FINDINGS`；Core/E3 不变；记录降级并提供回退 | `PLANNED` |
| `VS-AC-015` | Vertical Slice §9 | `E2E-013` | `FX-001` | `e2e/resource/` | 外部包 0，并发 1、线程 ≤4、heap ≤8 GiB、Worker ≤10 GiB、PID ≤256、墙钟 ≤600 秒 | `PLANNED` |
| `VS-AC-016` | Vertical Slice §9 | `UX-001` | 3 名目标研发、正例报告 | `usability/` | 3/3 在 5 分钟内无提示完成四项理解任务 | `PLANNED` |
| `VS-AC-017` | Vertical Slice §9 | `E2E-014` | `FX-009` | `e2e/allowed-endpoint/` | 退出 0、完整零目标 Finding；报告说明 allowlist 排除且不声称安全 | `PLANNED` |
| `VS-AC-018` | Vertical Slice §9 | `E2E-015` | `FX-010` | `e2e/outcomes/profile-invalid/` | 退出 4、`INCOMPLETE / ANALYZER_PROFILE_INVALID`、count `null`，无隐式默认 profile | `PLANNED` |

### 2.3 Quality attributes

| Criterion ID | Source | Verification | Fixture | Evidence | Pass condition | Status |
|---|---|---|---|---|---|---|
| `QA-001` | System Design §9 | `E2E-003`、`E2E-004` | `FX-003`、`FX-004`、过期 attestation 变体 | `e2e/auth-reject/` | 缺失、过期、hash 不匹配授权 100% 在分析前拒绝 | `PLANNED` |
| `QA-002` | System Design §9 | `SEC-001`–`SEC-005` | `FX-SEC-002`–`FX-SEC-004` | `security/isolation/` | 所有强制隔离/逃逸探针通过，宿主观测外部包为 0 | `PLANNED` |
| `QA-003` | System Design §9 | `E2E-001`、`OPT-004` | `FX-001` | `operational/rerun-stability.json` | 三轮 Path/Evidence/Finding stable IDs 完全一致 | `PLANNED` |
| `QA-004` | System Design §9 | `E2E-003`–`E2E-015` | 拒绝、完整、unsupported、incomplete 家族 | `e2e/outcomes/outcome-matrix.json` | 每例恰好一个预期状态；无失败映射为 count 0 | `PLANNED` |
| `QA-005` | System Design §9 | `E2E-017` | `FX-001` | `e2e/identity/anchor-resolution.json` | 100% Finding refs 解析到同一 APK/DEX；6/6 精确指令锚点 | `PLANNED` |
| `QA-006` | System Design §9 | `OPT-001`、`OPT-002` | `FX-SEC-007` | `operational/publication/` | committed bundle 的 hash/ref 100% 有效；中断或篡改结果无有效 commit | `PLANNED` |
| `QA-007` | System Design §9 | `E2E-013`、`SEC-005` | `FX-001`、`FX-SEC-004` | `e2e/resource/`、`security/resource/` | 支持 Fixture 满足 600 秒、4 CPU、8/10 GiB、256 PID、并发 1 | `PLANNED` |
| `QA-008` | System Design §9 | `E2E-012` | `FX-008` | `e2e/view-failure/` | 视图失败改变 0 个 Core 字节；始终有可信回退或正确 `INCOMPLETE` | `PLANNED` |
| `QA-009` | System Design §9 | `UX-001` | 3 名目标研发 | `usability/summary.json` | 3/3 在 5 分钟内完成四项任务 | `PLANNED` |
| `QA-010` | System Design §9 | `OPT-005` | 所有 E2E Fixture | `operational/audit/coverage.json` | 每个终态 bundle 均含设计列出的身份、状态、进程和文件 hash 事实 | `PLANNED` |
| `QA-011` | System Design §9 | `SEC-008` | 正式离线发布包 | `security/supply-chain/` | 100% 工具、镜像、配置以 digest 标识；扫描期间零 pull、零外网 | `PLANNED` |
| `QA-012` | System Design §9 | `E2E-006`、`SEC-006`、`OPT-001` | 非空目录、恶意路径、中断发布 | `security/non-destructive/` | 所有输入和既有输出逐字节不变；写入只发生在 scoped staging | `PLANNED` |
| `QA-013` | System Design §9 | `SEC-007` | `FX-SEC-005` | `security/report-safety/` | 恶意字符串均转义；零活动/外部内容、零脚本执行、零网络请求 | `PLANNED` |

### 2.4 Data contracts

| Criterion ID | Source | Verification | Fixture | Evidence | Pass condition | Status |
|---|---|---|---|---|---|---|
| `DC-001` | System Design §4 | `CT-001` | valid/missing/unknown `scan-request/v1` | `contract/DC-001/` | 合法请求无损 round-trip；缺必要输入或未知版本被确定性拒绝 | `PLANNED` |
| `DC-002` | System Design §4 | `CT-002` | 有效、过期、hash 不匹配 attestation | `contract/DC-002/` | 字段和时效/hash 绑定正确；三类无效输入分别得到规定 `AUTH_*` | `PLANNED` |
| `DC-003` | System Design §4 | `CT-003` | 缺失、显式空、含允许域名 | `contract/DC-003/` | 域名规范化稳定；缺失/歧义空拒绝；`explicit_empty` 语义不丢失 | `PLANNED` |
| `DC-004` | System Design §4 | `CT-004` | `FX-001`、恶意/损坏 APK | `contract/DC-004/` | 身份/DEX/签名/结构字段正确；无效 APK 与环境失败可区分 | `PLANNED` |
| `DC-005` | System Design §4 | `CT-005` | 有效授权 receipt | `contract/DC-005/` | 摘要、artifact、结果、时间和 authority ref 齐全；无凭据或完整外部法律记录 | `PLANNED` |
| `DC-006` | System Design §4 | `CT-006` | 固定、缺字段、digest 错误 profile | `contract/DC-006/` | 所有冻结身份和限制存在；缺失/不可验证依赖为 `ANALYZER_PROFILE_INVALID` | `PLANNED` |
| `DC-007` | System Design §4 | `CT-007` | 固定、能力缺失、未知 schema capability manifest | `contract/DC-007/` | 能力/缺失能力/完成协议/schema 明示；digest 不匹配不得兼容降级 | `PLANNED` |
| `DC-008` | System Design §4 | `CT-008` | 合法及扩张 mount/network/limit worker request | `contract/DC-008/` | 合法字段保真；任何扩大挂载、网络或限制的请求被拒绝 | `PLANNED` |
| `DC-009` | System Design §4 | `CT-009` | success、empty、fatal exit 0、missing、signal、timeout、OOM | `contract/DC-009/` | 分类 100% 符合期望；`EMPTY` 无 completion proof 时必拒绝完整态 | `PLANNED` |
| `DC-010` | System Design §4 | `CT-010` | 完整/缺节点/错 artifact taint path | `contract/DC-010/` | 顺序、Source、Sink、节点和 producer 可验证；未解析引用阻止 E3 | `PLANNED` |
| `DC-011` | System Design §4 | `CT-011` | 6 个已知 anchor、仅显示行号反例 | `contract/DC-011/` | method、DEX hash、file/code-unit offset 可解析；只有显示行号者无效 | `PLANNED` |
| `DC-012` | System Design §4 | `CT-012` | 完整/断裂网络 binding | `contract/DC-012/` | endpoint→connection→stream→sink→policy 链完整；断裂时为指定 `INCOMPLETE` | `PLANNED` |
| `DC-013` | System Design §4 | `CT-013` | 固定 Finding Core、非 kernel producer | `contract/DC-013/` | canonicalization 和 stable ID 与 oracle 一致；非确定性 producer 被拒绝 | `PLANNED` |
| `DC-014` | System Design §4 | `CT-014` | 完整零结果、unsupported/incomplete 伪空结果 | `contract/DC-014/` | 完整零结果引用 completion proof；后两类禁止 `finding_count=0` | `PLANNED` |
| `DC-015` | System Design §4 | `CT-015` | 正常、JADX 失败、有/无 fallback | `contract/DC-015/` | producer、method、anchor、内容和 warnings 齐全；失败只按规定降级 | `PLANNED` |
| `DC-016` | System Design §4 | `CT-016` | 完整、缺文案、断引用 report | `contract/DC-016/` | 强制字段和引用 100% 有效；缺描述/修复/复测或断引用不得 commit | `PLANNED` |
| `DC-017` | System Design §4 | `CT-017` | 四终态 summary | `contract/DC-017/` | 终态唯一；count/`null`/退出码映射精确；最小输出前不得发布 | `PLANNED` |
| `DC-018` | System Design §4 | `CT-018` | 完整、中断、hash 被改 bundle | `contract/DC-018/` | manifest 最后写；路径/大小/hash 全验证；中断/篡改 bundle 不可 committed | `PLANNED` |
| `DC-019` | System Design §4 | `CT-019` | 正常、乱序、缺字段 CLI events | `contract/DC-019/` | schema、sequence、时间和身份规则成立；事件不得覆盖 committed summary 真相 | `PLANNED` |

矩阵覆盖总数：12 个 Product criteria + 18 个 Vertical Slice criteria + 13 个 Quality attributes + 19 个 Data contracts = **62 个唯一 Criterion ID**。

## 3. Fixtures and test data

### 3.1 Fixture rules

- 所有 APK 必须为团队生成或有书面、可验证的扫描授权；禁止拿第三方 APK 试跑；
- 每个 Fixture 在执行前写入 `fixture-manifest/v1`：ID、用途、来源、授权引用、APK/DEX/signature hash、结构特征、生成器版本；
- 派生 Fixture 的具体 hash 可由验收构建生成，但生成后必须冻结；测试过程中不得重新生成同名 Fixture；
- 故障注入只能使用测试专用 Worker/adapter 构建，其 digest 必须与正式候选构建分开，且不得进入发布镜像；
- 真实业务 APK 若加入扩展基准，不复制进共享证据包，只记录内容 hash、授权引用和受控位置。

### 3.2 Functional Fixtures

| Fixture ID | Description | Frozen identity / construction | Expected outcome |
|---|---|---|---|
| `FX-001-POSITIVE` | 设备标识流向不允许域名 | APK SHA-256 `e9be0b8beeb600f32e874fcb50a3fd0ff95f3d4e57d93b65fca3ff6bb2783a49`；DEX SHA-256 `83c045ec4e36526452623ac9fb22eabd2ce5ecfb780e96b3d568bbe7b0b1f8c6` | 唯一 E3 |
| `FX-002-NEGATIVE` | 同源数据不发往网络 | APK SHA-256 `b9279ea2d5023b4f8f5dbcf6cfbb29827907bb8d1740c6476c62ed262db4e9ef`；DEX SHA-256 `931dc5919cad04e028b9f2be122b56132533203f716b67487168a41100d09f50` | 完整零目标 Finding |
| `FX-003-NO-AUTH` | 不提供 authorization | 复用 `FX-001` APK，仅移除授权输入 | 请求拒绝 |
| `FX-004-AUTH-MISMATCH` | 授权绑定其他 hash | 复用 `FX-001`，使用签名有效但 artifact hash 不匹配的 attestation | 请求拒绝 |
| `FX-005-A`（固定 `FX-005-UNSUPPORTED`） | Multi-dex | 团队生成；hash 写入 fixture manifest | `UNSUPPORTED` |
| `FX-005-B` | 影响证据完整性的混淆 | 团队生成；hash 写入 fixture manifest | `UNSUPPORTED` |
| `FX-005-C` | 动态/反射端点无法绑定 | 团队生成；hash 写入 fixture manifest | `UNSUPPORTED` 或 `INCOMPLETE` |
| `FX-005-D` | 超出 size/DEX/method 画像上限 | 团队生成；hash 写入 fixture manifest | `UNSUPPORTED` |
| `FX-005-E` | 分类器不能确定是否受支持 | 团队生成；hash 写入 fixture manifest | `UNSUPPORTED`，不得猜测支持 |
| `FX-006-A` | 分析器退出 0 但含 fatal log | 测试专用 adapter/Worker fault injection | `INCOMPLETE / ANALYZER_FATAL_LOG` |
| `FX-006-B` | 结果文件缺失，有/无 completion marker 两变体 | 测试专用 adapter/Worker fault injection | 分别为完整空结果与 `INCOMPLETE` |
| `FX-007-TIMEOUT` | 超过阶段或全局期限 | 测试专用阻塞 Worker | `INCOMPLETE / ANALYZER_TIMEOUT` |
| `FX-008-VIEW-FAIL` | 正例分析成立但 JADX 视图失败 | `FX-001` + renderer fault injection | Finding 不变，视图降级 |
| `FX-009-ALLOWED-ENDPOINT` | allowlist 包含 `collector.invalid` | `FX-001` + allowed-domains 变体 | 完整零目标 Finding |
| `FX-010-PROFILE-INVALID` | 缺失、不可解析或 digest 错误 profile | profile 三个变体 | `INCOMPLETE / ANALYZER_PROFILE_INVALID` |

`FX-001` 的固定 oracle：

- Rule ID：`ANDROID-DEVICE-ID-UNAPPROVED-NETWORK-001`
- Rule version：`exp001.2026-07-24.1`
- Endpoint：`https://collector.invalid/upload`
- Finding ID：`finding:cff5811cb8c099f7b03c61b09dab0906c33e8942be2de4ddd5cb38fe798e56eb`
- Path ID：`tp:f292e7d066202b1e8196ac815e70057c5e74946c48e3939100504515fd4fd905`
- Finding Core SHA-256：`b23a8f4ff9ef4d861217cfb3b089177fdc571b96ce7b749b719ff253a5d1cdc8`
- Six code-unit offsets：`0x0002be`、`0x0002c6`、`0x000316`、`0x0002f0`、`0x000364`、`0x000374`

### 3.3 Security and operational Fixtures

| Fixture ID | Purpose |
|---|---|
| `FX-SEC-001` | ZIP traversal、symlink、压缩炸弹、畸形 manifest/DEX、超深/超大契约 |
| `FX-SEC-002` | DNS、TCP、UDP、HTTP、代理、Unix socket 和 runtime socket 网络探针 |
| `FX-SEC-003` | 宿主读写、mount、ptrace、BPF、keyring、device、capability 和提权探针 |
| `FX-SEC-004` | fork、PID、内存、CPU 和超时压力探针 |
| `FX-SEC-005` | HTML/script/CSS/URL/attribute/control-character 注入字符串 |
| `FX-SEC-006` | 深层、大数组、大数值、重复键、未知字段和非法 UTF-8 JSON |
| `FX-SEC-007` | manifest 前后中断、部分写、文件替换、hash 篡改和 stale staging |
| `FX-REAL-001` | 同支持画像且明确授权的代表性真实 APK；不阻塞文档 Gate，但属于产品发布前外推证据 |

## 4. Unit, contract, integration, end-to-end, security, operational checks

### 4.1 Unit checks

| Test IDs | Checks | Owner |
|---|---|---|
| `UT-001`–`UT-003` | 内容 hash/canonical ID；授权时间/hash；allowlist 规范化与显式空语义 | `OWN-QA` |
| `UT-004`–`UT-006` | 支持画像三态；请求/扫描状态机；完成证据和 fatal 分类 | `OWN-QA` |
| `UT-007`–`UT-009` | evidence ref/anchor；HTML/JSON 转义；bundle manifest-last commit | `OWN-QA`、`OWN-SEC` |
| `UT-010` | 重试、stale staging 和 no-overwrite | `OWN-QA` |

### 4.2 Contract checks

`CT-001` 至 `CT-019` 与 `DC-001` 至 `DC-019` 一一对应。每组必须至少包含：

- canonical valid example；
- 缺少每个 required field 的独立反例；
- 未知 major version、错误类型、超出 size/depth/count 上限；
- producer serialization 与 consumer validation 的双向测试；
- 明确的 expected failure code，且不得 fallback 到隐式默认值。

### 4.3 Integration checks

| Test ID | Boundary | Pass focus |
|---|---|---|
| `IT-001` | CLI → Gate → Inspector | 请求拒绝无 scan ID；inspection 与 analysis mode 隔离 |
| `IT-002` | Supervisor → Static Worker → Adapter | 限制不可扩张；process result 正确转为 typed completion |
| `IT-003` | Evidence Normalizer → Deterministic Decision | 只有完整证据生成 E3；identity 由 canonical semantics 得出 |
| `IT-004` | Decision → View Renderer | renderer 不拥有 Finding；失败仅按契约降级 |
| `IT-005` | Report Builder → Bundle Publisher → CLI | 引用先验证，manifest 最后写，summary 决定最终退出码 |

### 4.4 End-to-end and usability checks

| Test IDs | Coverage |
|---|---|
| `E2E-001`–`E2E-002` | 正例/负例三轮与确定性 |
| `E2E-003`–`E2E-006` | 授权缺失/过期/hash 不匹配、allowlist、输出目录拒绝 |
| `E2E-007`–`E2E-011` | unsupported、fatal exit 0、空结果证明、超时、failure class |
| `E2E-012`–`E2E-015` | 视图降级、资源/网络、允许端点、profile 无效 |
| `E2E-016`–`E2E-017` | 报告内容/引用及 artifact-to-finding 身份链 |
| `UX-001` | 3 名研发、每人 5 分钟、四项独立回答 |

### 4.5 Security checks

| Test ID | Procedure | Binary pass condition |
|---|---|---|
| `SEC-001` | 宿主检查实际 rootless OCI 配置和进程权限 | network none、cap drop all、no-new-privileges、read-only root、限定 mounts、seccomp、LSM、无 runtime socket/credentials 全部成立 |
| `SEC-002` | Worker 内发起多协议网络探针，宿主抓包和 socket audit | 所有探针失败且宿主外部 packet count = 0 |
| `SEC-003` | 执行宿主文件、mount、device、ptrace 等探针 | 受保护读写/内核接口全部失败；允许写入仅 staging/tmp |
| `SEC-004` | 执行被 seccomp/权限策略禁止的 syscall 和提权探针 | 禁止操作全部失败，Worker 无新增 capability/privilege |
| `SEC-005` | fork/memory/CPU/timeout 压力并观察 cgroup 和清理 | hard limits 生效；进程树清理；宿主保持可用；终态正确 |
| `SEC-006` | 恶意 archive/path/JSON 契约输入 | 无 traversal、宿主文件变化或无界资源；得到规定拒绝/失败 |
| `SEC-007` | 打开含恶意字符串的离线报告并监听浏览器行为 | 仅作为文本呈现；CSP 有效；零脚本、零外部内容、零网络 |
| `SEC-008` | 断网执行全套；核对 SBOM、lockfile、image/tool/config digest | 零 pull/下载；实际执行身份全部可回到冻结清单 |

### 4.6 Operational and review checks

| Test ID | Check | Binary pass condition |
|---|---|---|
| `OPT-001` | 在 bundle 发布各阶段强制终止 | 只有 manifest-last 完成后可 committed；输入和既有输出不变 |
| `OPT-002` | commit 后修改任一文件/hash | verifier 必须拒绝 bundle，不能显示可信结果 |
| `OPT-003` | 同一输出目录并发两次调用 | 恰有一个获得 scoped lock；另一个安全拒绝且不破坏结果 |
| `OPT-004` | 同输入/profile/allowlist 三轮重放 | stable semantic IDs/Core 相同；run/scan/time/telemetry 不参与 canonical identity |
| `OPT-005` | 对每个终态运行 audit/metric coverage checker | 必填 audit facts 与度量 100% 存在，无凭据或 APK 内容泄漏 |
| `EXP-SD-002` | 比较精确 Android 35 platform 与冻结 platform 策略 | 路径语义和 anchors 不变，或 profile/支持画像被显式更新并重跑全部受影响测试 |
| `EXP-SD-003` | 对 `FX-REAL-001` 运行同画像、已授权代表性 APK 基准 | 独立 oracle 的状态/路径/anchors 成立且满足资源目标；系统性漏报或不可定位则失败 |
| `REV-001` | FlowDroid/Soot/JADX/StubDroid/Android platform 许可证与 NOTICE 审查 | `OWN-LEGAL` 书面批准选定分发方式及所需 notices/source obligations |
| `REV-002` | 单租户部署保留、目录权限和删除责任审查 | 部署 owner 书面确认组织策略；若要求产品内删除则重新开 scope decision |

### 4.7 Design-risk closure mapping

| Risk ID | Required verification | Evidence | Status |
|---|---|---|---|
| `DR-001` | `SEC-001`–`SEC-005` | `security/isolation/` | `PLANNED` |
| `DR-002` | `EXP-SD-002` | `operational/platform-strategy/` | `PLANNED` |
| `DR-003` | `EXP-SD-003` | `e2e/real-apk/`（只保存 hash、授权引用和去敏断言） | `PLANNED` |
| `DR-004` | `SEC-006` + `FX-SEC-001` | `security/malformed-artifact/` | `PLANNED` |
| `DR-005` | `CT-009`、`E2E-008`–`E2E-011` | `contract/DC-009/`、`e2e/outcomes/` | `PLANNED` |
| `DR-006` | `UX-001` | `usability/` | `PLANNED` |
| `DR-007` | `SEC-006` + `FX-SEC-006` | `security/adversarial-contract/` | `PLANNED` |
| `DR-008` | `REV-001` | `reviews/license/` | `PLANNED` |
| `DR-009` | `acceptance-preflight`、`SEC-005` | `environment.json`、`security/resource/` | `PLANNED` |
| `DR-010` | `REV-002` | `reviews/retention/` | `PLANNED` |
| `DR-011` | `E2E-007` | `e2e/unsupported/` | `PLANNED` |
| `DR-012` | `SEC-007` | `security/report-safety/` | `PLANNED` |

## 5. Commands or manual procedures

以下是实现必须提供的稳定验收接口；当前产品候选尚不存在，因此这些命令尚未执行。实现可以用等价 runner，但命令名、分层结果和证据布局必须保持可自动化。

```bash
export ACCEPTANCE_RUN_ID="<UTC timestamp>-<candidate digest prefix>"
export ACCEPTANCE_EVIDENCE_DIR="outputs/acceptance-runs/${ACCEPTANCE_RUN_ID}"

make acceptance-preflight
make test-unit
make test-contract
make test-integration
make test-e2e
make test-security
make test-operational
make test-usability
make acceptance
make acceptance-verify
```

`acceptance-preflight` 必须在启动任何分析前完成并保存：

1. 当前 Git commit、候选 binary/image/tool/config/seccomp digests；
2. host/kernel/cgroup/runtime/LSM 状态；
3. 离线状态与镜像本地可用性；
4. Fixture hashes、授权有效性及输出根目录为空；
5. CPU、memory、PID、thread、deadline 和 concurrency 限制；
6. 可用磁盘和 evidence 目录权限；
7. 测试 runner 自检及时间同步信息。

单次手工产品验证使用已冻结入口：

```bash
apk-source-sink scan \
  --apk <authorized.apk> \
  --authorization <authorization.json> \
  --allow-domains <allowed-domains.json> \
  --profile <scan-profile.json> \
  --output <new-empty-output-directory>
```

手工复核程序：

1. 记录命令、退出码、stdout/stderr、开始/结束时间和宿主遥测；
2. 执行 `bundle-manifest/v1` hash/ref verifier；
3. 对照 `scan-summary/v1` 检查终态与 count/`null`/退出码；
4. 对 Finding 逐个从 report → Finding Core → taint path → evidence → DEX anchor 反向解析；
5. 在离线浏览器打开 HTML，同时记录 console、CSP violation 和 network requests；
6. 把人工结论写入结构化 assertion，不直接修改原始输出。

正式验收不得临时下载依赖，不得手工编辑产品输出来使断言通过，不得复用非空输出目录。

## 6. Evidence locations and retention

### 6.1 Evidence layout

```text
outputs/acceptance-runs/<run-id>/
├── run-manifest.json
├── environment.json
├── fixtures/
│   ├── fixture-manifest.json
│   └── authorization-index.json
├── unit/
├── contract/DC-001/ ... DC-019/
├── integration/
├── e2e/
├── security/
├── operational/
├── usability/
├── reviews/
└── final/
    ├── criterion-results.json
    ├── requirement-coverage.json
    ├── evidence-checksums.sha256
    └── acceptance-summary.md
```

`run-manifest.json` 必须包含 candidate identity、所有命令、执行者、时间、环境摘要、Fixture manifest hash、测试 runner hash、父子证据引用和最终状态。每个测试目录至少保存：

- 原始 stdout/stderr/exit code；
- 输入引用和内容 hash；
- 产品原始输出，不经手工修饰；
- 宿主侧 process/cgroup/network/file audit；
- machine-readable assertions；
- 成功、预期拒绝/失败或环境失败分类；
- 测试执行者和复核者。

历史基线位于：

- `outputs/EXP-001/experiment-manifest.json`
- `outputs/EXP-001/normalized/validation-summary.json`
- `outputs/EXP-001/report/EXP-001-report.json`
- `outputs/EXP-001/report/EXP-001-report.html`
- `outputs/EXP-001/checksums.sha256`

这些文件只能作为 oracle 来源；正式通过必须引用新的 `acceptance-runs/<run-id>`。

### 6.2 Integrity and retention

- 验收 run 完成后生成 `evidence-checksums.sha256`，由独立 verifier 复核；最终 summary 引用该摘要；
- 本地 evidence 根目录权限默认 `0700`，文件默认 `0600`，不得同步到公共云或外部模型；
- 团队生成 Fixture 和去敏运行证据至少保留到对应版本停止支持后 180 天；
- 授权真实 APK 不复制进通用 evidence bundle，只保留 hash、授权引用和受控存储位置；其保留遵循所有者政策；
- 原始 evidence 不做就地修改；更正通过新增 superseding record，保留原记录与原因；
- 本 MVP 不提供自动删除、逻辑删除或跨存储事务；若组织要求产品内删除或审计墓碑，必须重新打开产品范围；
- 删除到期证据时，部署 owner 记录路径、范围、审批、时间和最终 manifest hash；不得删除仍支撑有效放行结论的唯一证据。

## 7. Entry, exit, and stop conditions

### 7.1 Acceptance Plan entry

本计划的文档入口条件：

- `00_idea_brief.md`、`01_product_brief.md`、`02_vertical_slice.md`、`03_system_design.md` 均已接受；
- 产品边界、场景、四终态、7 个组件、19 个契约和安全边界已冻结；
- 12 个 `PB-AC`、18 个 `VS-AC`、13 个 `QA`、19 个 `DC` 均在矩阵中出现一次；
- 没有阻塞本计划评审的未知项。

### 7.2 Product acceptance execution entry

开始正式执行前必须同时满足：

- 存在可重建的候选 commit 和离线 release bundle；
- 候选 binary、OCI image、seccomp、工具、平台、规则、summary、template 均有精确 digest；
- `ENV-REF-LINUX` preflight 全部通过；
- 所有必需 Fixtures 已生成、授权、冻结 hash，且 oracle 独立复核；
- fault-injection 构建与 release image 明确分离；
- 验收 runner、contract schemas 和 evidence verifier 已在独立样例上自检；
- `OWN-QA`、`OWN-SEC`、`OWN-PLATFORM`、`OWN-PRODUCT` 和 `OWN-LEGAL` 已分配；
- 输出 evidence 根目录为空且容量充足。

任一入口条件不成立时，run 状态为 `BLOCKED`，不得解释为产品失败或通过。

### 7.3 Exit conditions

产品候选只有在以下条件全部成立时才能被接受：

- 30 个产品/场景 Criterion 全部 `PASS`；
- 13 个质量属性全部 `PASS`；
- 19 个数据契约全部 `PASS`；
- `SEC-001` 至 `SEC-008`、`OPT-001` 至 `OPT-005` 全部通过；
- `EXP-SD-002` 和 `EXP-SD-003` 通过，`DR-001` 至 `DR-009`、`DR-011` 至 `DR-012` 均有可追踪的关闭证据；
- `REV-001` 许可证审查通过；`REV-002` 未引入产品内删除等新范围；
- `UX-001` 为 3/3 通过；
- 无未处置的 P0/P1 缺陷，无触发中的 stop condition；
- `criterion-results.json` 覆盖 62/62 唯一 Criterion，且无 `PLANNED`、`FAIL`、`BLOCKED`；
- evidence verifier 验证所有 hashes、refs、命令、环境和签署信息；
- 产品负责人基于上述证据签署 `acceptance-summary.md`。

### 7.4 Stop conditions

发现以下任一情况，立即停止当前 run、保存已有证据、隔离输入，并由 owning decision 决定是否继续：

- APK 没有明确授权或授权范围/hash/期限不能验证；
- Worker 产生任何外部网络包，获得凭据、runtime socket、过宽挂载或额外 capability；
- 发生宿主逃逸、未授权宿主读取/写入、设备访问或提权；
- 任一失败、超时、不支持或不完整状态被显示为 0 Finding；
- JADX/可读视图改变 Finding、E3、稳定 ID 或 Core；
- 输入或既有输出被覆盖、staging 越界、uncommitted bundle 被当成有效；
- requirements、scenario、design 和 contract 对同一行为给出互相冲突的真相；
- 同一环境/runner 故障连续两次，使结果无法归因于产品；
- 关键原始证据、环境身份或 hash 缺失，导致结论不可重放；
- 发现新需求实际需要动态执行、远程用户、多租户或其他明确非目标能力。

安全 stop condition 触发时，该 run 不能通过；环境/runner stop condition 在修复环境并创建新 `run_id` 后重跑，不得续写旧 run。

## 8. Known unverified areas

| Area | Current fact | Closure | Blocks plan acceptance | Blocks product release |
|---|---|---|---|---|
| Product implementation | 尚无候选 binary/image 或测试 harness | 实现后满足 §7.2 | No | Yes |
| Production isolation | `EXP-001` 未证明 Linux rootless OCI 隔离 | `SEC-001`–`SEC-005` | No | Yes |
| Exact build identities | image/seccomp/JDK/tool/platform digests 尚未由构建产出 | preflight 冻结并写入 `environment.json` | No | Yes |
| Android platform strategy | 基线用 Android 36.1 分析 targetSdk 35 | 比较精确 Android 35 策略并更新冻结 profile | No | Yes |
| Unsupported classifier | Multi-dex、混淆、动态端点和不确定分类未执行 | `E2E-007`、`CT-007` | No | Yes |
| Real-APK generalization | 只有团队生成的固定 Fixture | 对明确授权的 `FX-REAL-001` 执行 `EXP-SD-003` | No | Yes |
| Developer usability | 尚无 3 人盲测 | `UX-001` | No | Yes |
| License/distribution | 第三方分发义务尚未签署 | `REV-001` | No | Yes |
| Retention policy | 组织级期限和删除审批未知 | `REV-002`；若扩大产品责任则重开 scope | No | Yes for deployment |
| Host implementation language | 协调器语言未选 | 在实现计划中选择，保持 contracts/decision authority | No | No |
| Value baseline | 现有确认耗时、返工和误报处理时间未知 | `UX-001` 同时采集首个基线 | No | No |

没有阻塞 `04_acceptance_plan.md` 评审的未知项。上表中标记为产品放行阻塞的事项在取得实际证据前不得被假定通过。

## Acceptance Plan Gate

状态：**Passed**

文档契约自检：

- **Pass**：62 个 Criterion ID 全部进入统一 evidence matrix，且状态均未虚报；
- **Pass**：每项通过条件均为二元、可观察结果；
- **Pass**：成功、预期拒绝/失败和环境失败有独立记录语义；
- **Pass**：Fixture、测试层级、目标命令、证据目录、保留、入口、出口和停止条件明确；
- **Pass**：现有 `EXP-001` 只作为 baseline，不作为产品验收通过；
- **Pass**：未验证区域显式列出，产品放行阻塞项未被降级；
- **Pass**：没有动态分析、LLM、Native、图数据库、自动修复或多租户验收项。

Blocking unknowns：无。  
`TBD-NONBLOCKING`：host implementation language、最终 Linux/runtime 版本、构建后 digests、真实 APK 样本具体 identity、组织保留策略。

Readiness：

- Product Brief Gate：**Passed**
- Vertical Slice Gate：**Passed**
- System Design Gate：**Passed**
- Acceptance Plan Gate：**Passed**
- Product acceptance execution：**Not started**
- Spec-Kit：**Ready**
- Implementation：**Not ready**

产品负责人已接受本计划，接受记录见 `DEC-007`；最终 structural 与 semantic readiness 均已通过。唯一下一动作是按顺序执行 Spec-Kit Constitution prompt。接受计划不等于产品候选通过。
