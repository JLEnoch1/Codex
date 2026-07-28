# 03 System Design：授权 APK 确定性 Source–Sink 报告的最小本地系统

状态：**Accepted system design**  
阶段：Design only what `SCN-001` needs  
设计范围：`SCN-001`  
日期：2026-07-24  
接受日期：2026-07-24  
上游依据：[01_product_brief.md](01_product_brief.md)、[02_vertical_slice.md](02_vertical_slice.md)、[EXP-001 实验验收报告](EXP-001/EXP-001-report.md)、`DEC-003`、`DEC-005`  
设计决策：`DES-001` 至 `DES-010`；由 `DEC-005` 接受

本文只设计首个本地 CLI 垂直切片。产品动机和边界由 `01_product_brief.md` 拥有；用户行为、状态和退出码由 `02_vertical_slice.md` 拥有；验收执行方法由后续 `04_acceptance_plan.md` 拥有。

设计原则：

1. 一个组件只拥有一种明确决策权，事实生产、完整性判断、Finding 裁决和展示不得混为一体；
2. APK、分析器和渲染器均按不可信处理；
3. 跨边界只传递带版本、大小限制和内容摘要的文件契约，不传递框架内部对象；
4. 本地文件结果包是唯一权威存储，不引入数据库、对象存储、队列或远程服务；
5. 只有确定性 Evidence + Policy 可以创建 Finding Core；
6. 任一未证明完整的分析都必须终止为 `INCOMPLETE`，不得变成零目标 Finding。

## 1. System context and external actors

### Context

```mermaid
flowchart LR
    U["Android 研发工程师"] -->|"APK + 授权 + 允许列表 + Profile + 输出目录"| CLI["本地 CLI 系统"]
    CLI -->|"只读 APK / 固定配置"| OCI["Rootless OCI 隔离运行时"]
    OCI --> AW["一次性静态分析任务"]
    OCI --> VW["一次性可读视图任务"]
    AW -->|"版本化分析与证据事实"| CLI
    VW -->|"非权威 Code View"| CLI
    CLI -->|"已提交离线结果包"| FS["本地输出目录"]
    CLI -. "禁止" .-> NET["公网、生产内网和云服务"]
```

### External actors and resources

| ID | Actor or resource | Trust level | Provides | Receives | Boundary |
|---|---|---|---|---|---|
| `ACT-001` | Android 研发工程师/受托操作者 | Authenticated only by local deployment context | CLI 参数、授权声明、APK、允许列表、输出位置 | 事件流、退出码、JSON/HTML 报告 | 操作者不因此获得扫描任意第三方 APK 的授权 |
| `EXT-001` | APK and local policy files | Untrusted input | 原始 bytes 和声明 | 只读访问 | 不安装、不执行、不允许路径穿越 |
| `EXT-002` | Local filesystem | Trusted host resource | 输入读取、暂存、最终结果包 | 受限写入 | 产品不得覆盖或删除既有用户文件 |
| `EXT-003` | Rootless OCI runtime | Privileged relative to workers, not a decision owner | user namespace、cgroup、mount、seccomp、network namespace | Worker 状态和资源遥测 | 无远程 API；不得挂载 runtime socket |
| `EXT-004` | System clock | Host fact | 授权有效期、审计时间 | 无 | 不进入稳定 Finding 身份 |
| `EXT-005` | Local tool/profile bundle | Trusted only after digest verification | 引擎、平台、规则、摘要、模板和策略 | 无网络更新 | 扫描时不得从 registry 或网络拉取 |

### Reference deployment

生产参考平台冻结为：

- 单租户 Linux 主机；
- rootless OCI runtime；
- cgroup v2 可对非 root Worker 强制 CPU、内存和 PID 上限；
- 本地镜像与工具包已按 digest 安装；
- 一次只接受一个扫描；
- 扫描时没有公网或生产内网依赖。

macOS `sandbox-exec` 只保留为 `EXP-001` 实验事实，不是生产隔离。macOS 或 Windows 可通过受控 Linux VM 运行同一 OCI profile，但宿主差异必须单独验收，不能继承 Linux 结论。

### Explicitly absent

本设计没有：

- Web 服务、HTTP API、上传门户或后台队列；
- PostgreSQL、对象存储、缓存、图数据库或搜索索引；
- Rule/Model Registry 或通用插件市场；
- 动态设备、Native Worker、LLM、自动修复；
- 多租户、RBAC、组织账户、远程授权和报告分享；
- APK 执行、真实网络请求或生产凭据。

## 2. Component responsibilities and exclusions

### Component map

```mermaid
flowchart LR
    C1["CMP-001<br/>CLI & Scan Coordinator"] --> C2["CMP-002<br/>Input, Artifact & Authorization Gate"]
    C2 --> C3["CMP-003<br/>Isolation Supervisor"]
    C3 --> C4["CMP-004<br/>Static Analysis Worker + Adapter"]
    C4 --> C5["CMP-005<br/>Evidence & Deterministic Decision Kernel"]
    C5 --> C3
    C3 --> C6["CMP-006<br/>Readable View Worker"]
    C5 --> C7["CMP-007<br/>Report & Bundle Publisher"]
    C6 --> C7
    C1 --> C7
```

组件是逻辑责任边界，不要求成为常驻服务。`CMP-001`、`CMP-002`、`CMP-005` 和 `CMP-007` 可以是同一受信任本地进程中的独立模块；`CMP-004` 与 `CMP-006` 必须分别在一次性隔离任务中执行。

### Responsibilities

| Component | Owns | Must not own | Primary inputs | Primary outputs |
|---|---|---|---|---|
| `CMP-001 CLI & Scan Coordinator` | CLI 参数语法、请求/扫描生命周期、步骤编排、终态到退出码映射、事件顺序 | 授权真伪、支持画像、引擎完整性、Finding 裁决、报告内容 | CLI args、组件结果 | `scan-request/v1`、`cli-event/v1`、进程退出码 |
| `CMP-002 Input, Artifact & Authorization Gate` | APK 身份、签名/DEX manifest 校验、授权绑定、允许列表合法性、profile 文件身份和支持画像裁决 | 引擎 profile 语义、Source–Sink 路径、E3、代码视图、报告措辞 | APK、授权、允许列表、profile、artifact inspection facts | validated `artifact-manifest/v1` ref、`authorization-receipt/v1`、`UNSUPPORTED` 原因 |
| `CMP-003 Isolation Supervisor` | OCI 安全配置、只读/可写挂载、Worker 启停、资源与期限强制、信号和 cgroup 遥测 | 分析是否语义完整、路径内容、Finding、报告 | `worker-request/v1`、固定镜像 | Worker process record、资源遥测、环境失败 |
| `CMP-004 Static Analysis Worker + Adapter` | 固定 FlowDroid/Soot 执行、原始输出捕获、致命日志识别、成功/空/失败完成协议、DEX facts | 授权、允许域名业务裁决、E3、用户文案 | 只读 APK、固定规则/profile | `analysis-result/v1`、原始日志、引擎路径、DEX facts |
| `CMP-005 Evidence & Deterministic Decision Kernel` | 语义归一化、DEX Anchor、网络绑定、稳定 ID、完整零结果、允许列表匹配、Sanitizer 策略和 E3 Finding Core | 调用外部工具、代码展示、自由文本解释、终态发布 | `analysis-result/v1`、artifact/profile/allowlist | `taint-path/v1`、`dex-anchor/v1`、`network-binding-evidence/v1`、`finding-core/v1` 或显式空结果 |
| `CMP-006 Readable View Worker` | 对指定方法生成 Java-like 视图，并提供 Jimple/DEX 回退状态 | 创建、删除、升级或降级 Finding；宣称伪源码为原始源码 | APK、Anchor request、已固定 renderer | `code-view/v1` 或 `RENDER_*` degradation |
| `CMP-007 Report & Bundle Publisher` | 固定模板渲染、引用校验、文件摘要、提交清单和最终发布 | 重算 Finding、修改 evidence、覆盖既有目录、自动删除历史结果 | 所有已验证 contracts、运行元数据 | `report/v1` JSON/HTML、`scan-summary/v1`、`bundle-manifest/v1` |

### Decision authority

| Decision | Sole owner | Inputs allowed | Inputs forbidden |
|---|---|---|---|
| Request rejected before scan | `CMP-002` | 参数、输入可读性、APK hash、授权、allowlist | 分析结果、代码视图 |
| `UNSUPPORTED` | `CMP-002` | Artifact facts + frozen capability profile | 引擎“尽力而为”的部分输出 |
| Worker environment failure | `CMP-003` | runtime preflight、inspect、signal、cgroup/timeout | Finding count |
| Analysis complete/empty/failed | `CMP-004` | exit/signal、fatal patterns、completion marker、result artifact | 可读视图、报告是否生成 |
| Evidence complete/failed | `CMP-005` | complete analysis result、DEX facts、reference validation | 部分路径、展示文本 |
| Evidence identity and E3 | `CMP-005` | 完整 analysis result、DEX facts、allowlist、policy digest | JADX 行号、LLM、人工自由文本 |
| View degradation | `CMP-006` | renderer result and mappings | Finding state |
| Bundle committed | `CMP-007` | schema/ref/hash validation and durable writes | “大概完成”的组件状态 |
| CLI exit code | `CMP-001` | 已提交终态或请求拒绝 | 原始引擎进程码 |

## 3. End-to-end sequence for the vertical slice

### Main sequence

```mermaid
sequenceDiagram
    actor User as Android developer
    participant CLI as CMP-001 Coordinator
    participant Gate as CMP-002 Gate
    participant Iso as CMP-003 Isolation Supervisor
    participant Static as CMP-004 Static Worker
    participant Core as CMP-005 Evidence/Decision
    participant View as CMP-006 View Worker
    participant Pub as CMP-007 Publisher

    User->>CLI: scan request
    CLI->>Gate: scan-request/v1 + local paths
    Gate->>Gate: hash APK, validate args/auth/allowlist
    Gate->>Iso: artifact-inspection worker request
    Iso->>Static: restricted inspection mode
    Static-->>Gate: artifact-manifest/v1
    Gate->>Gate: bind authorization
    Gate-->>CLI: verified identity/auth inputs
    CLI->>CLI: allocate scan_id and record SCAN_ACCEPTED
    CLI->>Gate: classify frozen artifact/profile facts
    Gate-->>CLI: profile_supported or UNSUPPORTED
    CLI->>Iso: analysis worker-request/v1
    Iso->>Static: run pinned engine without network
    Static-->>Iso: analysis-result/v1 + raw artifacts
    Iso-->>CLI: process/cgroup telemetry
    CLI->>Core: verified analysis + artifact + policy
    Core->>Core: anchors, network binding, deterministic decision
    Core-->>CLI: finding-core/v1 or explicit-empty-result/v1
    CLI->>Iso: view worker-request/v1
    Iso->>View: render referenced methods only
    View-->>CLI: code-view/v1 or degradation
    CLI->>Pub: verified contracts + state
    Pub->>Pub: render, hash, validate refs, commit marker last
    Pub-->>CLI: committed scan-summary/v1
    CLI-->>User: terminal event + output path + exit code
```

`CMP-004` 的 inspection mode 和 analysis mode 可以使用同一 digest-pinned Worker image，但必须使用不同的 `worker-request.operation`、输出目录和期限。授权失败时只能执行只读身份检查，不得进入 analysis mode。

### Scenario step mapping

| Scenario step | Design execution | Accountable component | Supporting component |
|---|---|---|---|
| `SCN-001-S01` | CLI 将参数规范化为 request；冲突或缺失参数交给 Gate 拒绝 | `CMP-001` | `CMP-002` |
| `SCN-001-S02` | 先计算整 APK hash，再在受限 inspection mode 读取 ZIP/DEX/签名 facts | `CMP-002` | `CMP-003`、`CMP-004` |
| `SCN-001-S03` | 授权 hash、有效期、主体、用途和 allowlist 显式性校验 | `CMP-002` | — |
| `SCN-001-S04` | capability manifest 与 artifact/profile facts 做确定性匹配；成功后冻结 input set | `CMP-002` | `CMP-001` |
| `SCN-001-S05` | Supervisor 按 profile 启动一次性 analysis task；Worker 运行固定引擎 | `CMP-004` | `CMP-003` |
| `SCN-001-S06` | Adapter 联合进程、日志、marker 和工件形成唯一 completion result | `CMP-004` | `CMP-003` |
| `SCN-001-S07` | 构造 Taint Path、DEX Anchor、网络绑定和 evidence refs | `CMP-005` | — |
| `SCN-001-S08` | 允许列表和固定 Policy 对完整 evidence 作 E3 或显式空结果裁决 | `CMP-005` | — |
| `SCN-001-S09` | 只渲染被引用方法；失败返回 degradation 和 fallback | `CMP-006` | `CMP-003` |
| `SCN-001-S10` | 固定模板生成 JSON/HTML，校验事实引用和静态限制文案 | `CMP-007` | — |
| `SCN-001-S11` | 提交清单最后写入；Coordinator 输出终态和约定退出码 | `CMP-007` | `CMP-001` |

### Alternative and failure sequence

| Condition | Short-circuit point | Durable behavior | Terminal behavior |
|---|---|---|---|
| 参数、授权或 allowlist 无效 | Before `scan_id` | 有可写输出时生成 `request-rejection.json`；始终写 `stderr` event | Request rejected；exit `2` |
| Artifact 超出 capability profile | After `scan_id`, before analysis | Profile facts + `SUPPORT_*` reason | `UNSUPPORTED`；exit `3` |
| OCI runtime/preflight fails | Before Worker start, after scan accepted | Environment failure record | `INCOMPLETE / ENVIRONMENT`；exit `4` |
| Engine timeout/OOM/signal/fatal log | Completion check | Raw log、signal、resource telemetry | `INCOMPLETE / ANALYSIS`；exit `4` |
| No XML + verified zero marker | Completion check | `analysis-result.result_kind = EMPTY` | Continue to `COMPLETE_NO_TARGET_FINDING` |
| No XML + no verified zero marker | Completion check | Missing-result failure | `INCOMPLETE / ANALYSIS`；exit `4` |
| Endpoint is allowed | Deterministic decision | Explicit empty result with policy exclusion | `COMPLETE_NO_TARGET_FINDING`；exit `0` |
| Readable view fails | Rendering | `RENDER_READABLE_VIEW_FAILED` + DEX/Jimple fallback | Original complete state preserved |
| Report/ref validation fails | Reporting | Invalid bundle remains uncommitted | `INCOMPLETE / PRODUCT_INTERNAL`；exit `4` |
| Final commit fails | Publishing | No valid commit marker; staging retained and path disclosed | `INCOMPLETE / PRODUCT_INTERNAL`；exit `4` |

## 4. Data contracts with concrete examples

### Contract rules

All cross-boundary contracts:

- are UTF-8 JSON encoded against JSON Schema 2020-12;
- use a name and major version such as `taint-path/v1`;
- include `schema_version`, producer identity and artifact/config digests where applicable;
- reject duplicate JSON object keys, non-finite numbers, unknown enum values and absolute/symlink/`..` file references;
- are size-limited by `scan-profile/v1`; a limit violation is a contract failure, not truncation;
- use SHA-256 content digests;
- use deterministic JSON canonicalization for stable IDs; run timestamps and performance telemetry are excluded;
- never carry FlowDroid Java objects, Soot/Jimple object graphs, JADX ASTs or host file descriptors.

Versioning:

1. Required fields and enum semantics are immutable within one major version.
2. A producer may add optional fields within `v1`; consumers must ignore unknown optional fields but preserve raw contracts.
3. Removing a field, changing its meaning or widening a decision enum requires `v2`.
4. Unknown major versions fail closed as `INCOMPLETE / INTERNAL_CONTRACT_UNSUPPORTED`.
5. An engine or renderer upgrade changes producer identity and profile digest even when the schema major remains compatible.
6. Stable Finding/Evidence IDs are never reused across incompatible policy、engine capability、platform 或 summary digests.

### Contract catalog

| Contract ID and schema | Producer | Consumer | Required fields | Version/failure rule |
|---|---|---|---|---|
| `DC-001 scan-request/v1` | `CMP-001` | `CMP-002` | request ID；input refs；output ref；received time | Missing/unknown required input → request reject |
| `DC-002 authorization-attestation/v1` | Operator | `CMP-002` | subject；operator；purpose；APK SHA-256；validity；authority ref | Invalid/expired/mismatch → `AUTH_*` reject |
| `DC-003 allowed-domains/v1` | Operator | `CMP-002`、`CMP-005` | normalized domains；`explicit_empty`；source digest | Missing or ambiguous empty → request reject |
| `DC-004 artifact-manifest/v1` | `CMP-004` inspection mode | `CMP-002`、`CMP-005`、`CMP-007` | APK/Dex hash；size；signers；DEX list；structural features；producer | Malformed APK → request reject `INPUT_APK_INVALID`；inspection environment failure → request reject `ENV_INSPECTION_UNAVAILABLE` |
| `DC-005 authorization-receipt/v1` | `CMP-002` | `CMP-007` | attestation digest；artifact hash；verification result/time；authority ref | Never contains credentials or full external legal record |
| `DC-006 scan-profile/v1` | Local trusted bundle | All components | rule；limits；engine/platform/summary/template/seccomp/image digests；policy | Missing or unverifiable dependency → `ANALYZER_PROFILE_INVALID` |
| `DC-007 engine-capability-manifest/v1` | Build/release process | `CMP-002`、`CMP-004` | producer；supported features；unsupported features；completion protocol；output schemas | Exact digest required；no “compatible enough” fallback |
| `DC-008 worker-request/v1` | `CMP-001` | `CMP-003`、Worker | scan/artifact/profile IDs；operation；read/write mounts；deadlines；expected outputs | Worker may not expand mounts, network or limits |
| `DC-009 analysis-result/v1` | `CMP-004` | `CMP-005`、`CMP-007` | result kind；exit/signal；fatal status；completion proof；raw refs；engine/config identity | `EMPTY` requires verified completion proof |
| `DC-010 taint-path/v1` | `CMP-005` | `CMP-005` decision、`CMP-007` | path ID；artifact；source；ordered nodes；sink；completeness；producer | Any unresolved node/ref prevents E3 |
| `DC-011 dex-anchor/v1` | `CMP-005` | `CMP-007`、`CMP-006` | anchor ID；artifact/Dex hash；method descriptor；file/code-unit offset；confidence | Display line alone is invalid |
| `DC-012 network-binding-evidence/v1` | `CMP-005` | `CMP-005` decision、`CMP-007` | endpoint；connection construction；output-stream binding；sink anchor；policy result | If preflight accepted the profile but binding cannot be completed → `INCOMPLETE / EVIDENCE_NETWORK_BINDING_INCOMPLETE`, not E3 |
| `DC-013 finding-core/v1` | `CMP-005` | `CMP-007` | stable ID；rule/policy；E level；confidence；verdict；coverage；evidence refs；limitations | Only deterministic kernel may produce |
| `DC-014 explicit-empty-result/v1` | `CMP-005` | `CMP-007` | rule；artifact；completion ref；policy exclusions；finding count `0` | Forbidden for unsupported/incomplete scans |
| `DC-015 code-view/v1` | `CMP-006` | `CMP-007` | producer；method；requested anchors；language；mapping confidence；content ref；warnings | Failure degrades only if fallback exists |
| `DC-016 report/v1` | `CMP-007` | Operator | terminal state；facts；evidence refs；remediation；retest；limitations | Invalid refs or missing mandatory text → no commit |
| `DC-017 scan-summary/v1` | `CMP-007` | `CMP-001`、Operator | scan/artifact/profile IDs；one terminal state；count/null；failure/degradation；exit code | Published only after referenced minimum outputs |
| `DC-018 bundle-manifest/v1` | `CMP-007` | `CMP-001`、Operator | bundle ID；file paths/sizes/hashes；root identities；created time；commit state | Written last；absent/invalid means bundle uncommitted |
| `DC-019 cli-event/v1` | All via `CMP-001` | Operator/automation | event；request/scan ID when available；phase；timestamp；sequence；state/reason | Events informative；final truth is committed summary |

### Input and identity example

```json
{
  "schema_version": "scan-request/v1",
  "request_id": "req:01JEXAMPLE",
  "received_at": "2026-07-24T16:00:00+08:00",
  "inputs": {
    "apk": {"path": "/local/input/positive-signed.apk"},
    "authorization": {"path": "/local/input/authorization.json"},
    "allowed_domains": {"path": "/local/input/allowed-domains.json"},
    "scan_profile": {"path": "/local/profile/mvp-static-single-dex-v1.json"}
  },
  "output": {"path": "/local/output/scan-001", "overwrite": false}
}
```

```json
{
  "schema_version": "authorization-attestation/v1",
  "subject": "mobile-team-a",
  "operator": "developer@example.invalid",
  "purpose": "pre-release security remediation",
  "apk_sha256": "e9be0b8beeb600f32e874fcb50a3fd0ff95f3d4e57d93b65fca3ff6bb2783a49",
  "valid_from": "2026-07-24T00:00:00+08:00",
  "valid_until": "2026-08-24T00:00:00+08:00",
  "authority_reference": "LOCAL-AUTH-EXP-001"
}
```

```json
{
  "schema_version": "allowed-domains/v1",
  "domains": [],
  "explicit_empty": true,
  "source_digest": "sha256:<digest>"
}
```

```json
{
  "schema_version": "artifact-manifest/v1",
  "artifact_id": "apk:sha256:e9be0b8beeb600f32e874fcb50a3fd0ff95f3d4e57d93b65fca3ff6bb2783a49",
  "sha256": "e9be0b8beeb600f32e874fcb50a3fd0ff95f3d4e57d93b65fca3ff6bb2783a49",
  "size_bytes": 16811,
  "signers": [{"certificate_sha256": "22d067aafd500ef71b7f22ad0366361319c9a6274cde5a5d210bf1f165cb233a"}],
  "dex_files": [{
    "name": "classes.dex",
    "sha256": "83c045ec4e36526452623ac9fb22eabd2ce5ecfb780e96b3d568bbe7b0b1f8c6",
    "method_ids": 18
  }],
  "features": {
    "single_dex": true,
    "obfuscated": false,
    "native_code_present": false,
    "dynamic_code_loading_detected": false
  },
  "producer": {"name": "artifact-inspector", "version": "1.0.0", "config_digest": "sha256:<digest>"}
}
```

### Frozen profile and capability example

```json
{
  "schema_version": "scan-profile/v1",
  "profile_id": "mvp-static-single-dex-v1",
  "rule": {
    "id": "ANDROID-DEVICE-ID-UNAPPROVED-NETWORK-001",
    "version": "exp001.2026-07-24.1",
    "policy_digest": "sha256:<digest>"
  },
  "analysis": {
    "engine_id": "flowdroid-soot",
    "engine_version": "2.15.1",
    "engine_artifact_sha256": "51dadead47a173c494c2fa4855b1e8bd3b54e702a2c4b5ed58e60153009ae218",
    "adapter_version": "1.0.0",
    "capability_manifest_digest": "sha256:<digest>",
    "image_digest": "sha256:<release-analysis-image-digest>",
    "java_runtime": "OpenJDK 25.0.2",
    "android_platform_sha256": "2981111371989ae7141868d6162070c89f0f1d505f66ac9dc7fdfd4d8c744264",
    "source_sink_sha256": "3c2d6e93bafffb5e00f5f3d6ee9085fb74d1d3f9d2961d30b24ee93bd445bba4",
    "summary_pack_sha256": "862ec52e0b562a01f3885acfe783cb4bed9045de151dc06aea89708c0104fb08",
    "dex_tool_digest": "sha256:<release-dex-tool-digest>"
  },
  "renderer": {"id": "jadx", "version": "1.5.5", "image_digest": "sha256:<release-image-digest>"},
  "report": {"template_id": "device-id-remediation/v1", "template_digest": "sha256:<digest>"},
  "isolation": {"profile": "worker-isolation/v1", "seccomp_digest": "sha256:<release-seccomp-digest>"},
  "limits": {
    "apk_bytes_max": 20971520,
    "dex_method_ids_max": 20000,
    "concurrency": 1,
    "analysis_threads_max": 4,
    "java_heap_bytes_max": 8589934592,
    "worker_memory_bytes_max": 10737418240,
    "scan_wall_seconds_max": 600
  }
}
```

```json
{
  "schema_version": "engine-capability-manifest/v1",
  "engine": {"id": "flowdroid-soot", "version": "2.15.1", "adapter_version": "1.0.0"},
  "supported": {
    "apk_count": 1,
    "dex_count": 1,
    "obfuscated": false,
    "literal_endpoint": true,
    "reflection_required": false,
    "icc_required": false,
    "native_required": false,
    "dynamic_loading_required": false,
    "rules": ["ANDROID-DEVICE-ID-UNAPPROVED-NETWORK-001"]
  },
  "completion_protocol": {
    "nonempty": ["exit_zero", "no_fatal_log", "valid_result_artifact", "adapter_complete_marker"],
    "empty": ["exit_zero", "no_fatal_log", "verified_zero_marker", "adapter_complete_marker"]
  },
  "output_schemas": ["analysis-result/v1", "engine-path/v1", "dex-facts/v1"]
}
```

MVP 不承诺通用引擎可替换性。任何引擎替换都必须发布新的 capability manifest、profile digest、producer identity，并重新通过全部 `VS-AC-*`；只输出相同形状的 `taint-path/v1` 不构成语义兼容。

Profile matching uses three-valued feature facts: `SUPPORTED`、`UNSUPPORTED` or `UNKNOWN`. `CMP-002` may accept the scan profile only when every required fact is `SUPPORTED` and every excluded feature is demonstrably absent；any `UNKNOWN` becomes `UNSUPPORTED / SUPPORT_FEATURE_UNKNOWN`, never an optimistic complete scan.

### Worker and completion examples

```json
{
  "schema_version": "worker-request/v1",
  "scan_id": "scan:01JEXAMPLE",
  "operation": "STATIC_ANALYSIS",
  "artifact_sha256": "e9be0b8beeb600f32e874fcb50a3fd0ff95f3d4e57d93b65fca3ff6bb2783a49",
  "profile_digest": "sha256:<digest>",
  "image_digest": "sha256:<release-image-digest>",
  "mounts": {
    "input": {"container_path": "/input/sample.apk", "mode": "ro"},
    "profile": {"container_path": "/profile", "mode": "ro"},
    "output": {"container_path": "/out", "mode": "rw"}
  },
  "limits": {
    "wall_seconds": 540,
    "cpus": 4,
    "java_heap_bytes": 8589934592,
    "memory_bytes": 10737418240,
    "pids": 256
  },
  "network": "none",
  "expected_outputs": ["analysis-result/v1", "engine-path/v1", "dex-facts/v1"]
}
```

完整有路径：

```json
{
  "schema_version": "analysis-result/v1",
  "scan_id": "scan:01JEXAMPLE",
  "result_kind": "PATHS",
  "process": {"exit_code": 0, "signal": null, "timed_out": false},
  "fatal_log_match": false,
  "completion_proof": {
    "adapter_complete": true,
    "engine_result_present": true,
    "verified_zero_marker": false,
    "log_sha256": "sha256:<digest>",
    "raw_result_sha256": "sha256:<digest>"
  },
  "path_count": 1,
  "producer": {
    "engine": "flowdroid-soot@2.15.1",
    "adapter": "static-adapter@1.0.0",
    "profile_digest": "sha256:<digest>"
  }
}
```

完整空结果：

```json
{
  "schema_version": "analysis-result/v1",
  "scan_id": "scan:01JEXAMPLE-NEGATIVE",
  "result_kind": "EMPTY",
  "process": {"exit_code": 0, "signal": null, "timed_out": false},
  "fatal_log_match": false,
  "completion_proof": {
    "adapter_complete": true,
    "engine_result_present": false,
    "verified_zero_marker": true,
    "log_sha256": "sha256:<digest>",
    "raw_result_sha256": null
  },
  "path_count": 0,
  "producer": {
    "engine": "flowdroid-soot@2.15.1",
    "adapter": "static-adapter@1.0.0",
    "profile_digest": "sha256:<digest>"
  }
}
```

失败：

```json
{
  "schema_version": "analysis-result/v1",
  "scan_id": "scan:01JEXAMPLE-FAIL",
  "result_kind": "FAILURE",
  "process": {"exit_code": 0, "signal": null, "timed_out": false},
  "fatal_log_match": true,
  "completion_proof": {
    "adapter_complete": false,
    "engine_result_present": false,
    "verified_zero_marker": false,
    "log_sha256": "sha256:<digest>",
    "raw_result_sha256": null
  },
  "path_count": null,
  "failure_class": "ANALYSIS",
  "reason_code": "ANALYZER_FATAL_LOG"
}
```

### Evidence and Finding examples

现有可重放的完整 `v1` 示例包括：

- [Taint Path](EXP-001/normalized/taint-path.json)；
- [Network Binding Evidence](EXP-001/normalized/network-binding-evidence.json)；
- [Finding Core](EXP-001/normalized/finding-core.json)。

```json
{
  "schema_version": "dex-anchor/v1",
  "anchor_id": "ev:04c7b123d8aa97fe55ae7d5e72c006b68d4cc67faa272bc98c6854af5be06c30",
  "artifact_sha256": "e9be0b8beeb600f32e874fcb50a3fd0ff95f3d4e57d93b65fca3ff6bb2783a49",
  "dex_entry": "classes.dex",
  "dex_sha256": "83c045ec4e36526452623ac9fb22eabd2ce5ecfb780e96b3d568bbe7b0b1f8c6",
  "method_descriptor": "Lcom/example/exp001/positive/MainActivity;->readDeviceIdentifier()Ljava/lang/String;",
  "dex_file_offset": "0x0002be",
  "method_code_unit_offset": "0x0007",
  "role": "source",
  "mapping_confidence": "EXACT_INSTRUCTION"
}
```

```json
{
  "schema_version": "finding-core/v1",
  "finding_id": "finding:cff5811cb8c099f7b03c61b09dab0906c33e8942be2de4ddd5cb38fe798e56eb",
  "scan_id": "scan:01JEXAMPLE",
  "rule_id": "ANDROID-DEVICE-ID-UNAPPROVED-NETWORK-001",
  "rule_version": "exp001.2026-07-24.1",
  "decision_owner": {
    "component": "deterministic-finding-kernel",
    "version": "1.0.0",
    "policy_digest": "sha256:<digest>"
  },
  "evidence_level": "E3",
  "confidence": "high",
  "verdict": "HIGH_CONFIDENCE_STATIC",
  "coverage_status": "STATIC_COMPLETE_FOR_TARGET_RULE",
  "evidence_refs": [
    "tp:f292e7d066202b1e8196ac815e70057c5e74946c48e3939100504515fd4fd905",
    "ev:2e1e64ec212e26df54242157cc4ad3c57a9f0701af1f263aa7ec01d2637bf8ce"
  ],
  "runtime_status": "NOT_REQUESTED",
  "limitations": ["Static reachability is not proof that a runtime request succeeded."]
}
```

完整零目标裁决：

```json
{
  "schema_version": "explicit-empty-result/v1",
  "scan_id": "scan:01JEXAMPLE-NEGATIVE",
  "artifact_sha256": "b9279ea2d5023b4f8f5dbcf6cfbb29827907bb8d1740c6476c62ed262db4e9ef",
  "rule_id": "ANDROID-DEVICE-ID-UNAPPROVED-NETWORK-001",
  "analysis_completion_ref": "analysis-result:sha256:<digest>",
  "policy_exclusions": [],
  "finding_count": 0
}
```

Finding stable-ID canonical input includes Artifact/Dex identity, Rule/Policy identity, producer capability/profile identity and ordered semantic Evidence; it excludes `scan_id`, timestamps, output path, performance fields and display line numbers. `scan_id` remains in the stored object for provenance but is excluded from its stable ID hash.

### View, terminal and commit examples

```json
{
  "schema_version": "code-view/v1",
  "code_view_id": "cv:<digest>",
  "artifact_sha256": "e9be0b8beeb600f32e874fcb50a3fd0ff95f3d4e57d93b65fca3ff6bb2783a49",
  "producer": {"name": "jadx", "version": "1.5.5", "config_digest": "sha256:<digest>"},
  "method_descriptor": "Lcom/example/exp001/positive/MainActivity;->transmit(Ljava/lang/String;)V",
  "requested_anchor_ids": ["ev:1ed9c75c710e2101cb212d4ca4bfc986728127bc08776f085bc3aeee4f6e9650"],
  "language": "java-like-pseudocode",
  "mapping_confidence": "METHOD_EXACT_OFFSET_APPROXIMATE",
  "content_ref": "evidence/readable-view/transmit.java.txt",
  "warnings": ["Display lines are not original source lines."]
}
```

```json
{
  "schema_version": "report/v1",
  "scan_id": "scan:01JEXAMPLE",
  "state": "COMPLETE_FINDINGS",
  "finding_refs": [
    "finding:cff5811cb8c099f7b03c61b09dab0906c33e8942be2de4ddd5cb38fe798e56eb"
  ],
  "sections": {
    "description": "Device identifier reaches an unapproved network endpoint.",
    "proof_refs": ["tp:f292e7d066202b1e8196ac815e70057c5e74946c48e3939100504515fd4fd905"],
    "remediation_template": "stop_collection_or_block_unapproved_network_write/v1",
    "retest": "Expected COMPLETE_NO_TARGET_FINDING for the same rule."
  },
  "limitations": ["Static reachability is not runtime transmission proof."]
}
```

```json
{
  "schema_version": "scan-summary/v1",
  "scan_id": "scan:01JEXAMPLE",
  "state": "COMPLETE_FINDINGS",
  "artifact_sha256": "e9be0b8beeb600f32e874fcb50a3fd0ff95f3d4e57d93b65fca3ff6bb2783a49",
  "profile_digest": "sha256:<digest>",
  "finding_count": 1,
  "finding_ids": ["finding:cff5811cb8c099f7b03c61b09dab0906c33e8942be2de4ddd5cb38fe798e56eb"],
  "coverage": "STATIC_COMPLETE_FOR_TARGET_RULE",
  "runtime_confirmed": false,
  "failure": null,
  "degradations": [],
  "exit_code": 0
}
```

```json
{
  "schema_version": "bundle-manifest/v1",
  "bundle_id": "bundle:sha256:<canonical-file-index-digest>",
  "scan_id": "scan:01JEXAMPLE",
  "commit_state": "COMMITTED",
  "root_identities": {
    "artifact_sha256": "e9be0b8beeb600f32e874fcb50a3fd0ff95f3d4e57d93b65fca3ff6bb2783a49",
    "profile_digest": "sha256:<digest>",
    "scan_summary_sha256": "sha256:<digest>"
  },
  "files": [
    {"path": "report/report.json", "size_bytes": 12345, "sha256": "sha256:<digest>"},
    {"path": "report/report.html", "size_bytes": 23456, "sha256": "sha256:<digest>"}
  ],
  "created_at": "2026-07-24T16:00:10+08:00"
}
```

该示例为 `files` 数组的节选；真实 `bundle-manifest/v1` 必须索引除自身以外的全部已提交文件。

## 5. State model and failure taxonomy

### Durable state ownership

`CMP-001` owns the in-memory transition request；`CMP-007` owns durable state publication。Accepted scan 的每次转换先写入 `run-metadata.jsonl` staging journal；只有 `bundle-manifest/v1` 存在且可验证时，最终结果包才是已提交权威状态。

### Request states

```mermaid
stateDiagram-v2
    [*] --> REQUEST_RECEIVED
    REQUEST_RECEIVED --> REQUEST_REJECTED: 参数/授权/allowlist/输出门禁失败
    REQUEST_RECEIVED --> SCAN_ACCEPTED: 身份和授权通过
    REQUEST_REJECTED --> [*]
```

`REQUEST_REJECTED` 没有 `scan_id`，不会进入扫描状态机。

### Accepted scan states

```mermaid
stateDiagram-v2
    [*] --> ACCEPTED
    ACCEPTED --> PROFILE_CHECK
    PROFILE_CHECK --> UNSUPPORTED
    PROFILE_CHECK --> ANALYZING
    ANALYZING --> COMPLETION_CHECK
    COMPLETION_CHECK --> INCOMPLETE
    COMPLETION_CHECK --> EVIDENCING
    EVIDENCING --> INCOMPLETE
    EVIDENCING --> DECIDING
    DECIDING --> RENDERING
    RENDERING --> REPORTING
    RENDERING --> INCOMPLETE
    REPORTING --> PUBLISHING
    REPORTING --> INCOMPLETE
    PUBLISHING --> COMPLETE_FINDINGS
    PUBLISHING --> COMPLETE_NO_TARGET_FINDING
    PUBLISHING --> INCOMPLETE
    UNSUPPORTED --> [*]
    INCOMPLETE --> [*]
    COMPLETE_FINDINGS --> [*]
    COMPLETE_NO_TARGET_FINDING --> [*]
```

### State invariants

- terminal states are mutually exclusive and immutable after bundle commit;
- only `COMPLETE_FINDINGS` may reference `finding-core/v1`;
- only `COMPLETE_NO_TARGET_FINDING` may set `finding_count = 0`;
- `UNSUPPORTED` and `INCOMPLETE` must set Finding count and IDs to `null`;
- a complete state requires `analysis-result.result_kind` of `PATHS` or `EMPTY` with verified completion proof;
- telemetry, report rendering and view generation cannot change analysis result or Finding identity;
- retry creates a new `scan_id` and output directory; no automatic in-place retry or overwrite;
- a missing/invalid bundle manifest means uncommitted, regardless of files visible in the directory.

### Failure taxonomy and recovery

| Failure source/category | Owner | Example reason codes | Terminal/rejection behavior | Recovery |
|---|---|---|---|---|
| `AUTHORIZATION` | `CMP-002` | `AUTH_REQUIRED`, `AUTH_EXPIRED`, `AUTH_ARTIFACT_MISMATCH` | Request rejected；exit `2`；no analysis | Correct attestation and submit a new request |
| `INPUT` | `CMP-002` | `INPUT_ALLOWLIST_REQUIRED`, `INPUT_OUTPUT_NOT_EMPTY`, `INPUT_PATH_INVALID`, `INPUT_APK_INVALID` | Request rejected；exit `2` | Correct input；existing files remain untouched |
| `ENVIRONMENT_PRECHECK` | `CMP-003` | `ENV_INSPECTION_UNAVAILABLE` | Request rejected before `scan_id`；exit `2` | Repair local isolation runtime, then submit a new request |
| `SUPPORT` | `CMP-002` | `SUPPORT_MULTI_DEX`, `SUPPORT_OBFUSCATED`, `SUPPORT_DYNAMIC_ENDPOINT`, `SUPPORT_LIMIT_EXCEEDED`, `SUPPORT_FEATURE_UNKNOWN` | `UNSUPPORTED`；exit `3`；count `null` | Use a later supported profile；no same-profile retry |
| `ENVIRONMENT` | `CMP-003` | `ENV_ISOLATION_UNAVAILABLE`, `ENV_CGROUP_LIMIT_UNAVAILABLE`, `ENV_DISK_EXHAUSTED`, `ENV_WORKER_KILLED` | `INCOMPLETE`；exit `4`；count `null` | Repair environment, then run with new scan/output IDs |
| `ANALYSIS` | `CMP-004` | `ANALYZER_TIMEOUT`, `ANALYZER_OOM`, `ANALYZER_FATAL_LOG`, `ANALYZER_RESULT_MISSING`, `ANALYZER_PROFILE_INVALID` | `INCOMPLETE`；exit `4`；count `null` | Inspect evidence；manual retry only after cause changes |
| `EVIDENCE` | `CMP-005` | `EVIDENCE_ANCHOR_UNRESOLVED`, `EVIDENCE_NETWORK_BINDING_INCOMPLETE`, `EVIDENCE_REF_INVALID` | `INCOMPLETE / ANALYSIS`；exit `4` | Fix adapter/profile；partial evidence never becomes Finding |
| `PRODUCT_INTERNAL` | `CMP-007` | `INTERNAL_REPORT_INVALID`, `INTERNAL_REFERENCE_BROKEN`, `INTERNAL_PUBLICATION_FAILED` | `INCOMPLETE`；exit `4`；bundle may remain uncommitted | Preserve staging, disclose path, rerun after fix |
| `DEGRADATION` | `CMP-006` | `RENDER_READABLE_VIEW_FAILED` | Complete state preserved only with Jimple/DEX fallback | Report limitation；需要新视图时重新扫描到新 bundle，禁止静默修改 |

Accepted scan 的 `scan-summary.failure_class` 只有 `ENVIRONMENT`、`ANALYSIS` 和 `PRODUCT_INTERNAL` 三个值。`AUTHORIZATION`、`INPUT` 和 `ENVIRONMENT_PRECHECK` 尚未创建 scan；`SUPPORT` 对应 `UNSUPPORTED`；`DEGRADATION` 不是失败终态。`EVIDENCE_*` reason code 必须映射为 `failure_class = ANALYSIS`。

No automatic retry is allowed in MVP. It could hide nondeterminism, exceed the 10-minute user contract or mutate evidence. A human rerun always receives a new `scan_id`; stable semantic IDs are expected to remain equal when inputs and profile are equal.

## 6. Trust, authorization, privacy, and destructive-action boundaries

### Trust zones

| Zone | Contents | Trust assumption | Crossing rule |
|---|---|---|---|
| `TZ-0 Trusted host core` | `CMP-001`、`CMP-002`、`CMP-005`、`CMP-007` | Product code and pinned local profile are trusted after digest verification | Never parse engine internal objects；validate every Worker contract |
| `TZ-1 Untrusted inputs` | APK、authorization/allowlist files and embedded ZIP/DEX content | May be malformed, oversized, deceptive or hostile | Whole-file hashing is streaming；structural parsing occurs in isolated inspection mode |
| `TZ-2 Compromise-assumed workers` | Static engine、DEX tools、JADX | Tool and parser compromise is possible | Rootless isolated task, no network/credentials/socket, allowlisted mounts only |
| `TZ-3 Staging workspace` | Raw logs, contracts, reports before commit | Not authoritative；may be incomplete | 0700 directory；relative regular files only；validate before move/commit |
| `TZ-4 Committed bundle` | Manifest-indexed evidence and reports | Immutable to the product after commit | Product never edits/deletes；a new scan creates a new bundle |

### Authorization boundary

- Authorization must be explicit for every request and bind the exact APK SHA-256.
- `CMP-002` verifies presence, required fields, time window and artifact binding.
- The local attestation is an auditable technical control, not proof of legal ownership.
- Missing, expired or mismatched authorization prevents analysis mode.
- Artifact inspection before authorization is limited to streaming hash and sandboxed identity extraction；it must not run Source–Sink analysis.
- No remote legal/asset system is queried in MVP.

### Reference Worker isolation profile

Reference runtime: rootless Podman-compatible OCI execution on Linux with cgroup v2. The reference behavior uses features documented by Podman for read-only filesystems, `no-new-privileges`, seccomp profiles and rootless/resource controls: [Podman run documentation](https://docs.podman.io/en/latest/markdown/podman-run.1.html).

Every inspection, analysis and view task must satisfy:

| Control | Frozen requirement |
|---|---|
| Identity | Rootless runtime；new user namespace；container UID/GID mapped to an unprivileged subordinate range；process UID `65532`；never `--privileged` |
| Image | Local digest-pinned image；no tag-only reference；no pull at scan time；no package manager or interactive shell required at runtime |
| Network | `network=none`；no published ports；no host network；no DNS/proxy environment；no external packets observed |
| Capabilities | Drop `ALL`；no ambient, inheritable or file capabilities |
| Privilege | `no-new-privileges=true`；no setuid/setgid escalation |
| Root filesystem | Read-only；no writable container layer |
| Input mounts | APK and profile bundle are individual read-only mounts；no workspace-root or home-directory mount |
| Output mount | One scan-specific staging directory mounted `rw,nodev,nosuid,noexec`；output references must remain below it |
| Temporary files | Size-bounded tmpfs for `/tmp` and `/run`；no host `/tmp` bind |
| Host exposure | No Docker/Podman socket, SSH agent, cloud credentials, home directory, source repository, `/sys`, host devices or KVM |
| `/proc` | New PID namespace；standard sensitive paths remain masked/read-only；no host PID namespace |
| Seccomp | Checked-in `worker-seccomp/v1`, digest in `scan-profile/v1`, default action `SCMP_ACT_ERRNO`；`unconfined` is forbidden |
| LSM | SELinux enforcing or AppArmor enforcing；an unavailable/disabled required profile is `ENV_ISOLATION_UNAVAILABLE` |
| CPU | Hard cgroup quota `4.0` CPUs；preflight verifies enforcement |
| Memory | Static Worker hard cgroup limit 10 GiB；swap limit equals memory limit；Java heap hard maximum `-Xmx8g`，为 JVM native/metadata 留出 2 GiB |
| PIDs/files | PID limit `256`；nofile soft/hard limit `1024`；no TTY |
| Time | Whole scan 600 seconds；static task deadline 540 seconds；view task 30 seconds；remaining time reserved for evidence/report/publish |
| Concurrency | One accepted scan；one Worker task active at a time |
| Restart | No runtime restart policy；task is single-use and removed after outputs/telemetry are captured |

`worker-seccomp/v1` permits only the file, memory, signal, clock, thread/process, pipe/event and read-only process-introspection syscalls required by the pinned JDK and tools. It explicitly blocks:

- mount/umount/pivot-root and new namespace creation after start;
- ptrace and cross-process memory writes;
- BPF, perf events, kernel module operations and kexec/reboot;
- keyring operations;
- raw/packet sockets and AF_INET/AF_INET6/AF_NETLINK socket creation;
- device creation and host-handle opens;
- privilege-changing syscalls outside the pre-established unprivileged identity.

Thread creation remains allowed only within the PID/cgroup boundary. The exact generated profile file and SHA-256 become build evidence；changing it changes `scan-profile` identity and requires isolation regression.

### Isolation acceptance standard

Before a Worker image/profile can be released, tests must prove:

1. `inspect` shows rootless user namespace, UID `65532`, zero capabilities, `no-new-privileges`, read-only root, `network=none`, cgroup limits and the expected seccomp/LSM profile;
2. DNS, IPv4, IPv6, raw socket and Unix-proxy escape attempts cannot reach host/public/production networks, with host-side packet evidence showing zero external packets;
3. Worker cannot read host home, project root, runtime socket, environment secrets, `/proc/<host-pid>`, `/sys` or devices;
4. Worker cannot modify APK/profile/root filesystem or write outside its staging mount;
5. path traversal, ZIP slip, symlink, hardlink and absolute-path outputs are rejected;
6. fork/thread bombs stop at PID/cgroup limits and result in `INCOMPLETE`, not host exhaustion;
7. memory, CPU and wall-clock limits terminate the task and yield correct `ENV_*` or `ANALYZER_*` evidence;
8. mount, namespace, ptrace, BPF, keyring, device and privilege-escalation probes fail;
9. after task termination, no Worker process, mount or network namespace remains;
10. failure does not alter a previously committed bundle.

This standard is mandatory for production acceptance. `EXP-001` did not execute these tests.

### Credentials and data egress

- Workers receive no secrets and no inherited host environment except a fixed allowlist such as locale and tool paths.
- `HTTP_PROXY`, `HTTPS_PROXY`, `ALL_PROXY`, cloud credentials, SSH agent and runtime sockets are stripped.
- Container logs must not contain environment dumps, full authorization documents or APK bytes.
- No data is sent to LLM providers, telemetry SaaS, crash-reporting services or remote registries.
- Tool updates are an offline administrative operation；their hashes must be added to a new profile before use.

### Privacy, retention and deletion

- APK content, decompiled views and reports remain on the operator-controlled local filesystem.
- Output directories default to mode `0700`；files default to `0600`, subject to stricter local policy.
- The report includes an authorization receipt digest and authority reference, not unnecessary personal fields.
- MVP performs no automatic retention, logical deletion, background cleanup or key destruction.
- A committed bundle is immutable from the product perspective. The filesystem owner may remove it outside the product, but that operation is not represented as an in-product audit event.
- Successful staging is moved into the committed bundle；tmpfs is destroyed with the Worker.
- If publication cannot complete, staging is renamed to an explicitly uncommitted orphan path when possible and disclosed on `stderr`；MVP never silently deletes it.

This single-filesystem model removes the former “immutable evidence versus service retention deletion” conflict. Organizational retention duration remains deployment policy, not an MVP feature.

### Offline report safety

- `report.html` is a fixed template, not concatenated user HTML.
- APK strings, class/method names, endpoints, logs and remediation parameters are contextually escaped before rendering.
- Code views are emitted as text inside escaped `<pre>` content, never as executable markup.
- The report contains no JavaScript, iframe, object, embed, form, external stylesheet, web font or remote image.
- A restrictive CSP allows no network or executable content；endpoints are displayed as text rather than clickable URLs.
- All local references are validated relative regular-file paths under the committed bundle.
- Opening the report must produce zero network requests and must not modify local files.

### Destructive-action boundary

The scanner:

- never overwrites, merges into or recursively removes a nonempty output directory;
- never follows output symlinks or accepts an output path under the APK/profile input;
- never installs, launches or executes code from the APK;
- never sends messages, payments, requests or third-party traffic;
- never modifies the input APK, authorization or profile;
- never auto-remediates source code or repositories;
- never mutates a committed bundle；rerun means a new directory.

## 7. Technology choices and rejected alternatives

### Decisions

| Decision ID | Choice | Reason and evidence | Rejected alternatives | Invalidation condition |
|---|---|---|---|---|
| `DES-001` | One local trusted process with modular responsibilities plus ephemeral isolated tasks | `SCN-001` is synchronous, single-user and concurrency 1；services add no user value | Microservices, queue, Kubernetes, agent mesh | Multiple independent users or remote scheduling becomes an accepted requirement |
| `DES-002` | Rootless OCI reference isolation on Linux/cgroup v2 with frozen profile | Provides inspectable user/cgroup/mount/network/seccomp controls without multi-tenant platform scope | Host-only `sandbox-exec`；privileged Docker daemon task；Kubernetes；Firecracker in MVP | Same-kernel isolation cannot pass escape tests or threat model expands to hostile multi-tenant execution |
| `DES-003` | FlowDroid/Soot 2.15.1 as pinned analysis engine for this one slice | `EXP-001` positive 1/1/1, negative 0/0/0, stable semantic path；artifact SHA recorded | Broad “any taint engine” abstraction；immediate SootUp/Amandroid/commercial engine comparison | Supported-profile real APK benchmark or resource/state tests fail |
| `DES-004` | StubDroid summary pack, Source/Sink spec and Android platform are first-class profile inputs | Disabling summaries lost the tested path；platform/config change result semantics | Record only engine version；implicit host SDK selection | A verified engine configuration no longer depends on these inputs |
| `DES-005` | DEX instruction anchors plus deterministic evidence join | 6/6 EXP anchors resolve to original `classes.dex`；display lines are not authoritative | JADX lines, source debug lines or Jimple text as sole proof | DEX-to-path mapping cannot remain deterministic for supported profile |
| `DES-006` | Deterministic kernel is the sole Finding owner | Prevents engine text, renderer and future LLM from changing E3 | Engine directly emits product Finding；renderer/LLM decides severity | Product explicitly adopts a reviewed new decision authority and updates upstream boundary |
| `DES-007` | JADX 1.5.5 is a non-binding, isolated renderer with Jimple/DEX fallback | EXP view exists and Finding survives its removal | Full APK decompilation as prerequisite；JADX text as Evidence | 3/3 developer blind test cannot locate issue with the view/fallback |
| `DES-008` | Versioned JSON contracts + SHA-256 + deterministic canonicalization | Local CLI needs inspectable artifacts；EXP proves raw XML contains unstable telemetry | Raw FlowDroid XML as product contract；Java object serialization；database rows as evidence | Data volume or interoperability requires another encoding and migration is defined |
| `DES-009` | One local manifest-indexed bundle is the sole authoritative store | Removes PostgreSQL/object-store dual-write and recovery ambiguity | PostgreSQL + object store；remote blob store；search index | Accepted multi-user/query/retention requirements cannot be served locally |
| `DES-010` | No generic engine plug-in API in MVP；exact capability manifest is mandatory | Same output shape does not imply same semantics；fixed slice needs one evidenced engine | Claim all `taint-path/v1` producers are interchangeable | A second engine is benchmarked and semantic compatibility/migration rules are accepted |

### Technology evidence status

| Technology | Status for this design | Evidence | What is not claimed |
|---|---|---|---|
| FlowDroid/Soot 2.15.1 | Selected for `SCN-001` only | [EXP-001 report](EXP-001/EXP-001-report.md), pinned artifact SHA | General Android accuracy or all APK support |
| StubDroid summaries | Required pinned analysis input | EXP path disappears without modeled `String.getBytes` propagation | All library semantics are complete |
| Android 36.1 platform JAR for targetSdk 35 Fixture | Accepted baseline with limitation | Exact SHA and stable Fixture result | Correct platform strategy for broader APKs |
| Android build tools / DEX facts | Selected anchor basis | Six exact DEX offsets in EXP | Source line reconstruction |
| JADX 1.5.5 | Selected display baseline | EXP Java-like views；not referenced by Finding identity | Original source recovery or Finding authority |
| Rootless OCI isolation | Design decision, unverified in product | Official runtime controls and explicit acceptance standard | That macOS `sandbox-exec` already satisfies production isolation |

### Deferred implementation choice

The host coordinator implementation language is `TBD-NONBLOCKING`. It must support:

- strict JSON Schema validation and duplicate-key rejection;
- bounded streaming hashing/parsing;
- safe argv-based process launch without shell interpolation;
- monotonic deadlines, signal handling and cgroup telemetry;
- fsync/rename or equivalent durable local publication;
- deterministic canonicalization tests.

Language selection cannot change contracts, authority boundaries or scenario behavior.

## 8. Observability, audit, recovery, and operability

### Structured events

`CMP-001` writes one JSON object per line to `stderr` for diagnostics/progress and the final user summary to `stdout`. Each `cli-event/v1` has:

- monotonically increasing `sequence`;
- `request_id` and, after acceptance, `scan_id`;
- UTC timestamp plus monotonic elapsed milliseconds;
- component, phase, event and severity;
- optional stable `reason_code`;
- no APK content, credentials or uncontrolled stack dump.

The only user-visible phases are:

```text
REQUEST
IDENTITY
AUTHORIZATION
PROFILE_CHECK
ANALYZING
COMPLETION_CHECK
EVIDENCING
DECIDING
RENDERING
REPORTING
PUBLISHING
TERMINAL
```

No percentage is emitted because engine progress cannot be measured reliably.

### Audit facts

Every accepted scan records:

- request and scan IDs;
- APK, DEX and signer digests;
- authorization attestation digest, authority reference and verification result;
- allowlist digest and normalized domains;
- rule, policy, profile, image, engine, adapter, platform, summary, source/sink, renderer, template, isolation and seccomp digests;
- state transitions with component and timestamp;
- Worker argv digest, exit/signal, fatal-match result and completion proof;
- cgroup CPU, peak memory, PID peak, wall time and termination reason;
- every contract and report file hash;
- final bundle commit validation result.

Raw argv values that expose host paths are stored in normalized logical form；host home paths and personal usernames are not required in the report.

### Metrics for local acceptance

| Metric ID | Measure | Source |
|---|---|---|
| `OP-001` | Whole scan wall time and per-phase duration | Coordinator monotonic clock |
| `OP-002` | Static/view task CPU, memory peak and PID peak | OCI/cgroup telemetry |
| `OP-003` | Worker exit, signal, timeout, OOM and fatal-log classification | Supervisor + adapter |
| `OP-004` | Paths before/after normalization and Finding count/null | Analysis/Evidence contracts |
| `OP-005` | Contract validation failures by schema/reason | Every consumer |
| `OP-006` | Renderer degradation and fallback used | `code-view/v1` |
| `OP-007` | Bundle files, bytes, hashes and reference count | Publisher |
| `OP-008` | External network packet count during security test | Host-side observation |

### Startup and per-scan preflight

Before analysis mode, the system verifies:

1. output path is safe and empty/nonexistent;
2. sufficient disk space for the profile’s staging bound;
3. system clock is available for authorization checks;
4. OCI runtime is rootless and local;
5. cgroup v2 CPU/memory/PID controllers are enforceable;
6. image exists by digest without a pull;
7. seccomp and LSM profiles are enabled and match digests;
8. no network, host socket, device or broad bind mount appears in the resolved Worker config;
9. all tool/profile artifacts match their SHA-256;
10. concurrency lock is free.

Failure after `scan_id` creation produces `INCOMPLETE / ENVIRONMENT`. The concurrency lock contains PID/start-time metadata and is never broken solely by age；stale ownership must be proven by process identity before a new scan starts.

### Publication protocol

1. Reserve an output path without overwriting.
2. Create a scan-specific staging directory with mode `0700`.
3. Write each contract/report to a temporary regular file in the same filesystem.
4. Flush and rename each file to its final relative path.
5. Validate schemas, references, sizes and hashes from disk, not only memory.
6. Write `scan-summary.json`.
7. Build the complete file index.
8. Write and flush `bundle-manifest.json` last with `commit_state = COMMITTED`.
9. Flush the containing directory where supported.
10. Emit `scan_terminal` only after rereading and validating the manifest.

`bundle-manifest.json` does not list itself to avoid self-hash recursion. Its hash is printed in the terminal event. A bundle is accepted only when both the file index and terminal-event hash verify.

### Recovery

| Incident | Recovery behavior |
|---|---|
| Process stops before scan acceptance | No scan exists；optional rejection file only |
| Worker stops | Supervisor captures signal/cgroup state；publisher attempts an `INCOMPLETE` bundle |
| Host process stops before commit | Output remains uncommitted；next invocation reports orphan path and never treats it as result |
| Report file corrupts before commit | Contract/ref check fails；no manifest |
| Committed file later changes | Manifest verification returns diagnostic `BUNDLE_TAMPERED_OR_CORRUPT` and does not rewrite the original scan terminal；tampered content is not trusted |
| View task fails | Use verified Jimple/DEX fallback and record degradation |
| Disk fills during publish | Keep prior committed bundles untouched；current scan becomes incomplete if a failure record can be published |
| Same request rerun | New scan/output；reuse no mutable prior state；compare stable semantic IDs |

The MVP has no resume-in-place. Recovery is inspect, correct cause and run again with a new output directory.

### Operator-visible final line

```text
state=COMPLETE_FINDINGS findings=1 runtime_confirmed=false output=/local/output/scan-001 manifest_sha256=<digest> exit=0
```

For `UNSUPPORTED` or `INCOMPLETE`, `findings=null` and `reason_code` are mandatory.

## 9. Quality attributes with measurable targets

| Quality ID | Attribute | Measurable target | Design mechanism | Evidence owner |
|---|---|---|---|---|
| `QA-001` | Authorization | 100% of missing/expired/mismatched attestations rejected before analysis mode | Hash binding + Gate | `04_acceptance_plan.md` |
| `QA-002` | Isolation | 100% mandatory isolation/escape probes pass；zero external packets | Rootless OCI profile + host observation | `04_acceptance_plan.md` |
| `QA-003` | Determinism | Same APK/profile/allowlist three runs produce identical Path/Evidence/Finding stable IDs | Canonical semantics exclude telemetry | `04_acceptance_plan.md` |
| `QA-004` | Outcome correctness | All tested reject/complete/unsupported/incomplete cases map to exactly one expected state；no failure maps to count `0` | Sole state owners + typed completion | `04_acceptance_plan.md` |
| `QA-005` | Evidence integrity | 100% Finding refs resolve to same APK/DEX；6/6 EXP nodes are exact instruction anchors | Content-addressed contracts | `04_acceptance_plan.md` |
| `QA-006` | Publication integrity | A committed bundle has 100% valid hashes/refs；any interrupted bundle lacks a valid commit marker | Manifest-last protocol | `04_acceptance_plan.md` |
| `QA-007` | Resource bound | Supported Fixture completes within 600 s, 4 CPUs, Java heap 8 GiB, Worker memory 10 GiB and PID 256；concurrency 1 | cgroup/profile deadlines | `04_acceptance_plan.md` |
| `QA-008` | View independence | View failure changes zero Finding Core bytes and always yields verified fallback or `INCOMPLETE` | Separate Worker/contract | `04_acceptance_plan.md` |
| `QA-009` | Usability | 3/3 target developers identify issue, location, remediation and retest within 5 minutes | Fixed report template | `04_acceptance_plan.md` |
| `QA-010` | Auditability | Every terminal bundle contains all listed identity, state, process and file-hash facts | Run journal + manifests | `04_acceptance_plan.md` |
| `QA-011` | Supply-chain identity | 100% executed images/tools/configs referenced by immutable digest；zero scan-time pulls | Offline profile bundle | `04_acceptance_plan.md` |
| `QA-012` | Non-destructive behavior | Existing output/input files remain byte-identical in all rejection/failure tests | No overwrite + scoped staging | `04_acceptance_plan.md` |
| `QA-013` | Offline report safety | Hostile APK strings are escaped；HTML contains zero active/external content；opening report causes zero network requests | Fixed template + CSP + reference validation | `04_acceptance_plan.md` |

No availability/SLA, horizontal scaling or high-throughput target exists in the MVP.

## 10. Design risks and planned experiments

| Risk ID | Risk / unknown | Current status | Planned experiment or review | Pass / invalidation signal |
|---|---|---|---|---|
| `DR-001` | Rootless OCI profile may not contain a compromised parser/JVM | Unverified；product-release critical | `EXP-SD-001`：run inspection/escape/resource suite against reference image/profile | All `QA-002` probes pass；any host escape/packet invalidates `DES-002` |
| `DR-002` | targetSdk 35 Fixture currently uses Android 36.1 platform | Known limitation | `EXP-SD-002`：compare exact Android 35 and frozen strategy | No semantic/anchor change, or profile strategy updated |
| `DR-003` | Synthetic Fixture may not generalize to authorized real APK in same profile | Unverified | `EXP-SD-003`：at least one authorized representative APK benchmark | State, anchors and resource targets pass；systemic miss invalidates `DES-003` |
| `DR-004` | APK/signature/DEX inspection itself exposes parser attack surface | Unverified | `EXP-SD-004`：malformed ZIP/DEX, bombs, traversal, symlink and fuzz corpus | No host write/read/escape；bounded terminal outcome |
| `DR-005` | Completion markers/fatal patterns may be version-specific | Partially evidenced | `EXP-SD-005`：matrix of success paths, success empty, fatal exit 0, missing artifact, signal, timeout and OOM | 100% expected classification；any false complete invalidates adapter |
| `DR-006` | Renderer/fallback may not help target developers | Unverified | `EXP-SD-006`：3-person 5-minute blind report test | 3/3 pass or redesign report/view |
| `DR-007` | Large/malicious Worker contracts may exhaust trusted host parser | Unverified | `EXP-SD-007`：schema size/depth/count bounds and adversarial JSON | Bounded rejection without host exhaustion |
| `DR-008` | FlowDroid/Soot/JADX distribution and license obligations may affect packaging | Review pending | `REV-SD-001`：legal/license/NOTICE and source-offer review for chosen distribution | Written approval and required notices before release |
| `DR-009` | Rootless cgroup enforcement differs by host configuration | Known platform risk | `EXP-SD-008`：startup preflight on reference Linux image | Hard limits demonstrably enforced；otherwise `ENV_CGROUP_LIMIT_UNAVAILABLE` |
| `DR-010` | Local operator retention may conflict with organization policy | Deployment policy unknown | `REV-SD-002`：deployment owner selects directory/retention controls | Does not change MVP unless in-product deletion becomes required |
| `DR-011` | Obfuscation/dynamic-feature detection may incorrectly accept an uncertain APK | Unverified | `EXP-SD-009`：known clear, obfuscated, Multi-dex, reflection/dynamic-load and ambiguous fixture matrix | Every uncertain/unsupported fixture is `UNSUPPORTED`；any false acceptance invalidates profile classifier |
| `DR-012` | Malicious APK strings may become active HTML or external references | Unverified | `EXP-SD-010`：HTML/URL/script/CSS injection corpus plus browser network observation | All content renders as text；CSP holds；zero script execution and network requests |

None of these unknowns blocks accepting the design for entry into acceptance planning. `DR-001` through `DR-009` and `DR-011` through `DR-012` remain release evidence requirements and cannot be converted to “assumed pass.”

Stop implementation and reopen the owning decision if:

- any failure can be published as `COMPLETE_NO_TARGET_FINDING`;
- Worker receives network, credentials, broad host mounts or runtime socket;
- Finding requires JADX text or non-deterministic inference;
- engine/platform/summary/policy changes without result identity change;
- bundle publication needs two authoritative stores;
- a new accepted requirement introduces remote users, multi-tenancy or APK execution.

## 11. Traceability table

### Component traceability

| Component | Scenario steps | Quality attributes | Produced contracts | Consumed contracts |
|---|---|---|---|---|
| `CMP-001` | `S01`、`S04`、`S11` | `QA-004`、`QA-007`、`QA-010` | `DC-001`、`DC-008`、`DC-019` | `DC-017`、`DC-018` |
| `CMP-002` | `S02`、`S03`、`S04` | `QA-001`、`QA-004`、`QA-010`、`QA-012` | `DC-005`；support decision | `DC-001`–`DC-004`、`DC-006`、`DC-007` |
| `CMP-003` | Supports `S02`、`S05`、`S09` | `QA-002`、`QA-007`、`QA-011`、`QA-012` | Process/cgroup telemetry | `DC-006`–`DC-008` |
| `CMP-004` | `S05`、`S06` | `QA-002`、`QA-004`、`QA-007`、`QA-011` | `DC-004`、`DC-009`、raw engine/Dex facts | `DC-006`–`DC-008` |
| `CMP-005` | `S07`、`S08` | `QA-003`–`QA-005`、`QA-008` | `DC-010`–`DC-014` | `DC-003`、`DC-004`、`DC-006`、`DC-009` |
| `CMP-006` | `S09` | `QA-002`、`QA-008`、`QA-011` | `DC-015` | `DC-004`、`DC-006`、`DC-008`、`DC-011` |
| `CMP-007` | `S10`、`S11` | `QA-005`、`QA-006`、`QA-009`、`QA-010`、`QA-012` | `DC-016`–`DC-018` | `DC-004`–`DC-006`、`DC-009`–`DC-015` |

`Sxx` in the table abbreviates `SCN-001-Sxx`.

### Responsibility mapping from Vertical Slice

| Vertical Slice responsibility | System component | Decision boundary |
|---|---|---|
| `RESP-CLI` | `CMP-001` | Request syntax, lifecycle and exit mapping |
| `RESP-ARTIFACT` | `CMP-002` with isolated facts from `CMP-004` | Artifact identity and profile facts |
| `RESP-AUTH` | `CMP-002` | Authorization/allowlist acceptance |
| `RESP-PROFILE` | `CMP-002` | Supported versus `UNSUPPORTED` |
| `RESP-ANALYSIS` | `CMP-004` under `CMP-003` controls | Static engine execution |
| `RESP-ADAPTER` | `CMP-004` | Complete/path/empty/failure semantics |
| `RESP-EVIDENCE` | `CMP-005` | Normalized evidence and stable IDs |
| `RESP-DECISION` | `CMP-005` | E3 or explicit empty result |
| `RESP-VIEW` | `CMP-006` | Non-binding view/degradation |
| `RESP-REPORT` | `CMP-007` | Fixed report representation |
| `RESP-PUBLISH` | `CMP-007` | Committed bundle truth |

### Contract coverage

Every cross-component arrow in the context, component and sequence diagrams resolves to `DC-001` through `DC-019` or process/cgroup telemetry owned by `CMP-003`. No component depends on an undocumented database table, message topic, framework object or remote API.

## System Design Gate

状态：**Passed**

文档契约自检：

- **Pass**：每种决策权只有一个 owner；
- **Pass**：每个跨边界数据契约都有 producer、consumer、required fields 和 version/failure rule；
- **Pass**：所有失败具有终态或明确恢复行为；
- **Pass**：授权、工具、凭据、数据、目标、挂载、网络、capabilities、seccomp 和 destructive-action 边界均显式；
- **Pass**：所有 7 个组件都追踪到 `SCN-001` 步骤或可测质量属性；
- **Pass**：所有重大技术决策都有理由、被否定方案和失效条件；
- **Pass**：没有数据库、队列、插件中心或后续能力等不可追踪组件。

事实：

- `EXP-001` 已证明固定正/负例、六个 DEX Anchor、确定性 Finding 和失败/零结果区分；
- `EXP-001` 未证明生产 OCI 隔离、真实 APK 外推或用户盲测。

Blocking unknowns：无。  
`TBD-NONBLOCKING`：host implementation language、构建后 image/seccomp digest、精确 Android platform 策略、授权签名机制、组织保留策略。

Readiness：

- Product Brief Gate：**Passed**
- Vertical Slice Gate：**Passed**
- System Design Gate：**Passed**
- Acceptance Plan Gate：**Passed**
- Spec-Kit：**Ready**
- Implementation：**Not ready**

本设计已冻结；验收计划不得以测试便利为由改变组件决策权、四终态语义、数据契约或安全边界。
