# 02 Vertical Slice：本地 CLI 生成授权 APK 的确定性修复报告

状态：**Accepted vertical slice**  
阶段：Define one end-to-end scenario  
场景 ID：`SCN-001`  
日期：2026-07-24  
接受日期：2026-07-24  
上游依据：[01_product_brief.md](01_product_brief.md)、[EXP-001 实验验收报告](EXP-001/EXP-001-report.md)、`DEC-001`、`DEC-003`

本文只定义一个可独立演示、可验收的端到端场景及其同一请求内的替代和失败行为。它不选择生产组件、不定义服务拓扑，也不扩大 `01_product_brief.md` 的产品边界。

规范词“必须”“不得”“只能”表示首个切片的可验收行为；命令和 JSON 示例冻结用户可见语义，精确数据 Schema、组件边界和原子发布实现由 `03_system_design.md` 拥有。

## 1. Scenario name and user value

### Scenario

> Android 研发工程师通过本地 CLI 扫描一个明确授权、处于 MVP 支持画像内的 APK，确认设备标识是否沿完整静态路径流向非允许网络域名，并获得可定位、可修复、可复测的离线 JSON/HTML 报告。

### Primary success

对 `EXP-001` 正例执行目标规则后：

- 请求通过授权、输入和支持画像门禁；
- 静态分析完整结束；
- 生成且只生成 1 个确定性 E3 Finding；
- Finding 包含 6 个可回到 `classes.dex` 的关键节点、完整 Source–Sink 路径和网络端点绑定；
- Java 风格视图只帮助阅读，不参与 Finding 裁决；
- JSON/HTML 报告明确回答“是什么、凭什么、改哪里、怎么复测”；
- CLI 以 `COMPLETE_FINDINGS` 和退出码 `0` 结束。

### User value

目标研发不需要理解污点分析器内部实现，即可在一次本地流程中：

1. 确认扫描是否完整完成；
2. 确认哪个设备标识进入了哪个网络写入；
3. 沿原始 DEX 锚点核验证据；
4. 阅读对应方法的非权威代码视图；
5. 依据固定模板修改数据采集或网络发送逻辑；
6. 知道修复后的复测通过条件。

### Slice boundary

主场景只覆盖一个授权 APK 和一个固定规则。负例、拒绝、`UNSUPPORTED`、`INCOMPLETE` 以及可读视图降级是同一 CLI 场景的替代行为，不是新增产品场景。动态执行、LLM、Native、多租户和其他规则不参与本切片。

## 2. Preconditions and fixture

### Actor and environment

| Item | Required precondition |
|---|---|
| Actor | 有权扫描并保留目标 APK 和报告的 Android 研发工程师或受托操作者 |
| Deployment | 单租户、本地或受控内网；一次只处理一个 APK |
| Network | 核心分析默认无网络出口；APK 不被安装或执行 |
| Resources | 最大 4 个分析线程、Java 最大堆 8 GiB、总墙钟上限 10 分钟 |
| Output location | 操作者可访问的本地空目录；默认不得覆盖任何既有文件 |
| Policy | 固定规则、允许域名列表和扫描画像均由本地文件显式提供 |
| Authorization | 授权声明必须绑定 APK 身份、授权主体、用途和有效时间 |

### Fixtures

| Fixture ID | Purpose | Identity or construction | Expected behavior |
|---|---|---|---|
| `FX-001-POSITIVE` | 主成功流 | [positive-signed.apk](EXP-001/fixtures/positive-signed.apk)，APK SHA-256 `e9be0b8beeb600f32e874fcb50a3fd0ff95f3d4e57d93b65fca3ff6bb2783a49` | 1 个 E3，`COMPLETE_FINDINGS` |
| `FX-002-NEGATIVE` | 完整零目标结果 | [negative-signed.apk](EXP-001/fixtures/negative-signed.apk)，APK SHA-256 `b9279ea2d5023b4f8f5dbcf6cfbb29827907bb8d1740c6476c62ed262db4e9ef` | 0 个目标 Finding，`COMPLETE_NO_TARGET_FINDING` |
| `FX-003-NO-AUTH` | 授权门禁 | `FX-001-POSITIVE`，但不提供授权文件 | 请求拒绝，分析器不启动 |
| `FX-004-AUTH-MISMATCH` | 授权绑定 | `FX-001-POSITIVE`，授权文件声明另一个 APK hash | 请求拒绝，分析器不启动 |
| `FX-005-UNSUPPORTED` | 支持边界 | 一个已授权但具有 Multi-dex、动态端点或超限特征的 APK；精确二进制由 `04_acceptance_plan.md` 登记 | `UNSUPPORTED`，不得输出 0 Finding |
| `FX-006-ANALYZER-FAIL` | 核心失败 | 对 `FX-001-POSITIVE` 注入“进程码 0 但包含致命错误”或“缺失完成证据” | `INCOMPLETE` |
| `FX-007-TIMEOUT` | 超时 | 对 `FX-001-POSITIVE` 注入核心阶段超时 | `INCOMPLETE` |
| `FX-008-VIEW-FAIL` | 非裁决视图失败 | 对 `FX-001-POSITIVE` 注入可读视图生成失败 | Finding Core 不变，报告回退到中间表示或 DEX 指令 |
| `FX-009-ALLOWED-ENDPOINT` | 允许列表决策 | `FX-001-POSITIVE`，但允许列表显式包含 `collector.invalid` | 0 个目标 Finding，`COMPLETE_NO_TARGET_FINDING` |

`FX-001-POSITIVE` 和 `FX-002-NEGATIVE` 是已有真实可重放 APK。故障注入点和 `FX-005-UNSUPPORTED` 的精确 fixture identity 属于验收计划，不阻塞本场景行为定义。

### Fixed rule

| Field | Value |
|---|---|
| Rule ID | `ANDROID-DEVICE-ID-UNAPPROVED-NETWORK-001` |
| Rule version baseline | `exp001.2026-07-24.1` |
| Source | `Settings.Secure.ANDROID_ID` |
| Sink | 绑定到网络连接的 `OutputStream.write(byte[])` |
| Endpoint condition | 端点可静态解析，且不在操作者显式提供的允许域名列表中 |
| Finding condition | Source–Sink 路径、精确 DEX 锚点、网络绑定和固定 Sanitizer 策略全部满足 |
| Decision owner | 确定性程序分析与固定策略；可读视图不得裁决 |

## 3. Trigger

### User action

目标 CLI 触发形式为：

```text
apk-source-sink scan \
  --apk <authorized.apk> \
  --authorization <authorization.json> \
  --allow-domains <allowed-domains.json> \
  --profile <scan-profile.json> \
  --output <new-empty-output-directory>
```

该命令是本切片的目标接口，当前文档产出不表示产品命令已经实现。

### Required request semantics

- 五个参数全部必填；
- 空允许列表是合法输入，但必须以文件内容显式声明，省略文件不是空列表；
- 输出目录必须尚不存在或为空，CLI 默认不覆盖、合并或删除既有结果；
- 授权文件中的 APK SHA-256 必须与实际输入一致；
- 输入参数、APK 身份和授权绑定验证完成前，不得启动核心分析；
- 请求通过上述门禁后才分配 `scan_id` 并成为一次扫描。

### Request rejection versus scan outcome

缺少参数、缺少授权、授权与 APK 不匹配、允许列表缺失或输出目录不符合要求时，请求在扫描创建前被拒绝。请求拒绝：

- 不属于四种扫描终态；
- 不产生 Finding；
- 不启动核心分析；
- 必须向 `stderr` 输出机器可读的 `request_rejected` 事件；
- 若输出路径本身有效且可写，可额外写入 `request-rejection.json`；
- CLI 退出码为 `2`。

请求一旦被接受，必须且只能进入以下一个终态：

| CLI exit code | Terminal state | Meaning |
|---:|---|---|
| `0` | `COMPLETE_FINDINGS` | 分析完整，存在目标 Finding |
| `0` | `COMPLETE_NO_TARGET_FINDING` | 分析完整，未发现目标规则的完整路径 |
| `3` | `UNSUPPORTED` | 输入或程序特征超出冻结支持画像 |
| `4` | `INCOMPLETE` | 环境、核心分析或产品内部步骤未完整结束 |

退出码 `0` 只表示扫描操作完整结束，不表示 APK 安全；自动化调用方必须读取终态和 Finding 数量。

## 4. Main flow with numbered observable steps

下表是 `SCN-001` 的唯一主成功流。`RESP-*` 是待 `03_system_design.md` 映射到组件的职责，不预先指定实现框架。

| Step ID | User-observable step | Required behavior | Observable event or artifact | Design responsibility |
|---|---|---|---|---|
| `SCN-001-S01` | 接收 CLI 请求 | 解析五个必填参数，拒绝未知冲突参数，不覆盖输出 | `request_received` 或结构化 `request_rejected` | `RESP-CLI` |
| `SCN-001-S02` | 固定样本身份 | 以只读方式计算 APK SHA-256、DEX SHA-256 和签名摘要；不安装、不执行 APK | `artifact_identified`；候选 `artifact-manifest.json` | `RESP-ARTIFACT` |
| `SCN-001-S03` | 校验授权与本地策略输入 | 验证授权必填字段、有效时间、APK hash 绑定和显式允许列表 | `authorization_verified`；授权回执 | `RESP-AUTH` |
| `SCN-001-S04` | 接受扫描并检查支持画像 | 分配 `scan_id`，固定规则/配置/资源摘要；检查单 DEX、大小、方法数和已知不支持特征 | `scan_accepted`；随后为 `profile_supported` 或终态 `UNSUPPORTED` | `RESP-PROFILE` |
| `SCN-001-S05` | 隔离执行核心静态分析 | 在无网络、受资源上限约束的环境中分析固定 Source–Sink 规则 | `analysis_started`、阶段名、期限；原始分析日志 | `RESP-ANALYSIS` |
| `SCN-001-S06` | 判定分析是否完整 | 联合进程终止、致命日志、完成标记和结果工件判断；进程码 0 不单独代表成功 | `analysis_completed` 或带分类的 `INCOMPLETE` | `RESP-ADAPTER` |
| `SCN-001-S07` | 建立可回溯证据 | 对完整路径归一化，绑定每个关键节点的 DEX 方法描述符和指令偏移，并建立网络端点绑定 | `evidence_normalized`；路径、锚点和网络绑定 evidence | `RESP-EVIDENCE` |
| `SCN-001-S08` | 进行确定性裁决 | 只依据固定规则和完整证据产生 E3；完整空结果产生显式零目标结果；不得由视图或文本模型补全 | `finding_decided` 或 `no_target_finding_decided` | `RESP-DECISION` |
| `SCN-001-S09` | 生成非权威可读视图 | 生成相关方法的 Java 风格视图；失败时回退到中间表示或 DEX 指令，不改变 Finding Core | `readable_view_ready` 或 `readable_view_degraded` | `RESP-VIEW` |
| `SCN-001-S10` | 生成修复报告 | 生成离线 JSON/HTML，包含状态、证据、限制、固定修复建议和复测条件；所有引用必须可解析 | 暂存的 `report.json`、`report.html` | `RESP-REPORT` |
| `SCN-001-S11` | 发布终态输出 | 校验输出包内引用和摘要，最后发布终态摘要；打印终态、Finding 数、输出路径和退出码 | `scan_terminal`；已发布的结果包 | `RESP-PUBLISH` |

### Main-flow expected evidence

`FX-001-POSITIVE` 的主流必须得到：

- `state = COMPLETE_FINDINGS`；
- `finding_count = 1`；
- Finding ID  
  `finding:cff5811cb8c099f7b03c61b09dab0906c33e8942be2de4ddd5cb38fe798e56eb`；
- canonical Finding Core SHA-256  
  `b23a8f4ff9ef4d861217cfb3b089177fdc571b96ce7b749b719ff253a5d1cdc8`；
- path ID  
  `tp:f292e7d066202b1e8196ac815e70057c5e74946c48e3939100504515fd4fd905`；
- endpoint `https://collector.invalid/upload`；
- 6 个关键 DEX 锚点：`0x0002be`、`0x0002c6`、`0x000316`、`0x0002f0`、`0x000364`、`0x000374`；
- `runtime_confirmed = false` 和“静态可达不等于运行时已发送”的披露；
- 退出码 `0`。

这些具体身份来自 `EXP-001`，用于首个固定 Fixture 的回归，不承诺其他 APK 产生相同数量或 ID。

## 5. Alternative and failure flows

### Outcome rules

| Flow ID | Trigger or condition | Required outcome | Forbidden interpretation |
|---|---|---|---|
| `ALT-001` | `FX-002-NEGATIVE` 完整分析结束，并有显式成功完成证据，但无结果 XML | `COMPLETE_NO_TARGET_FINDING`、`finding_count = 0`、退出码 `0` | 不得表述为 APK 安全；不得因“无 XML”直接判零结果 |
| `ALT-002` | 可读代码视图失败，但完整证据和 Finding Core 已成立 | 保持 `COMPLETE_FINDINGS`；记录 `READABLE_VIEW_DEGRADED`；回退到中间表示或 DEX 指令 | 不得删除、降级或重算 Finding |
| `ALT-003` | `FX-001-POSITIVE` 的端点由允许列表显式批准 | `COMPLETE_NO_TARGET_FINDING`、`finding_count = 0`、退出码 `0`；报告记录端点已被策略排除 | 不得生成 E3，也不得把策略排除表述为 APK 安全 |
| `FAIL-001` | 授权缺失、过期或与 APK hash 不匹配 | 扫描前拒绝，退出码 `2`，核心分析不启动 | 不得生成 scan outcome 或 Finding |
| `FAIL-002` | 允许域名文件缺失，或“空列表”未被显式声明 | 扫描前拒绝，退出码 `2` | 不得把缺失策略解释为空列表 |
| `FAIL-003` | 输出目录非空、不可安全使用或请求参数不完整 | 扫描前拒绝，退出码 `2`；不修改既有文件 | 不得静默覆盖或部分合并 |
| `FAIL-004` | 已授权 APK 为 Multi-dex、混淆、超资源画像，或端点必须通过动态行为解析 | `UNSUPPORTED`、`finding_count = null`、退出码 `3`，列出未覆盖特征 | 不得输出 0 Finding 或安全结论 |
| `FAIL-005` | 核心分析超时、OOM、异常退出或解析失败 | `INCOMPLETE`、`failure_class = ANALYSIS`、`finding_count = null`、退出码 `4` | 不得复用已有或部分 Finding |
| `FAIL-006` | 分析进程退出码为 0，但日志含致命错误 | `INCOMPLETE`、原因 `ANALYZER_FATAL_LOG` | 不得仅依据进程码认定完成 |
| `FAIL-007` | 无结果 XML，且没有可验证的成功零结果完成标记 | `INCOMPLETE`、原因 `ANALYZER_RESULT_MISSING` | 不得与 `ALT-001` 混淆 |
| `FAIL-008` | Worker、运行时、隔离环境或磁盘在扫描接受后失效 | `INCOMPLETE`、`failure_class = ENVIRONMENT`、退出码 `4` | 不得归类为目标规则零结果 |
| `FAIL-009` | 报告或终态输出无法完成校验或原子发布 | `INCOMPLETE`、`failure_class = PRODUCT_INTERNAL`、退出码 `4`；CLI 明确指出输出可能不完整 | 不得声称已有完整报告 |
| `FAIL-010` | 已提供的固定 scan profile 无法解析、校验或解析到本地分析依赖 | `INCOMPLETE`、`failure_class = ANALYSIS`、原因 `ANALYZER_PROFILE_INVALID`、退出码 `4` | 不得回退到未记录的默认 profile |

### Failure taxonomy

每个拒绝、`UNSUPPORTED` 或 `INCOMPLETE` 都必须提供稳定的 `reason_code`。前缀表达责任域，使环境失败可以与产品或分析失败区分：

| Prefix | Class | Examples |
|---|---|---|
| `AUTH_*` | Authorization rejection | `AUTH_REQUIRED`、`AUTH_EXPIRED`、`AUTH_ARTIFACT_MISMATCH` |
| `INPUT_*` | Request rejection | `INPUT_ALLOWLIST_REQUIRED`、`INPUT_OUTPUT_NOT_EMPTY` |
| `SUPPORT_*` | Unsupported profile | `SUPPORT_MULTI_DEX`、`SUPPORT_DYNAMIC_ENDPOINT`、`SUPPORT_LIMIT_EXCEEDED` |
| `ENV_*` | Environment failure | `ENV_WORKER_UNAVAILABLE`、`ENV_DISK_EXHAUSTED` |
| `ANALYZER_*` | Core analysis failure | `ANALYZER_TIMEOUT`、`ANALYZER_FATAL_LOG`、`ANALYZER_RESULT_MISSING` |
| `INTERNAL_*` | Product internal failure | `INTERNAL_REPORT_INVALID`、`INTERNAL_PUBLICATION_FAILED` |
| `RENDER_*` | Non-authoritative degradation | `RENDER_READABLE_VIEW_FAILED` |

`RENDER_*` 只有在权威证据和最低报告仍完整时才是降级；若最低 JSON/HTML 报告无法产生，则必须升级为 `INCOMPLETE / PRODUCT_INTERNAL`。

## 6. Data examples and external dependencies

### Authorization input example

```json
{
  "schema_version": "authorization-attestation/example-v0",
  "subject": "mobile-team-a",
  "operator": "developer@example.invalid",
  "purpose": "pre-release security remediation",
  "apk_sha256": "e9be0b8beeb600f32e874fcb50a3fd0ff95f3d4e57d93b65fca3ff6bb2783a49",
  "valid_from": "2026-07-24T00:00:00+08:00",
  "valid_until": "2026-08-24T00:00:00+08:00",
  "authority_reference": "LOCAL-AUTH-EXP-001"
}
```

### Explicit empty allowlist example

```json
{
  "schema_version": "allowed-domains/example-v0",
  "domains": [],
  "explicit_empty": true
}
```

### Scan profile input example

```json
{
  "schema_version": "scan-profile/example-v0",
  "profile_id": "mvp-static-single-dex-v1",
  "rule_id": "ANDROID-DEVICE-ID-UNAPPROVED-NETWORK-001",
  "rule_version": "exp001.2026-07-24.1",
  "limits": {
    "apk_bytes_max": 20971520,
    "dex_method_ids_max": 20000,
    "analysis_threads_max": 4,
    "java_heap_bytes_max": 8589934592,
    "wall_clock_seconds_max": 600
  },
  "network": "deny",
  "concurrency": 1
}
```

示例中的 `schema_version` 不是最终跨组件契约版本；最终字段类型、规范化、枚举和迁移规则由 `03_system_design.md` 冻结。

### Observable CLI events

CLI 至少输出稳定的阶段名，不输出无法验证的百分比。示意：

```jsonl
{"event":"scan_accepted","scan_id":"scan:example","phase":"PROFILE_CHECK"}
{"event":"analysis_started","scan_id":"scan:example","phase":"ANALYZING"}
{"event":"finding_decided","scan_id":"scan:example","finding_count":1}
{"event":"scan_terminal","scan_id":"scan:example","state":"COMPLETE_FINDINGS","finding_count":1,"exit_code":0,"output":"<output-directory>"}
```

拒绝示意：

```json
{"event":"request_rejected","reason_code":"AUTH_REQUIRED","exit_code":2}
```

### Terminal summary examples

正例：

```json
{
  "schema_version": "scan-summary/example-v0",
  "scan_id": "scan:example-positive",
  "state": "COMPLETE_FINDINGS",
  "artifact_sha256": "e9be0b8beeb600f32e874fcb50a3fd0ff95f3d4e57d93b65fca3ff6bb2783a49",
  "rule_id": "ANDROID-DEVICE-ID-UNAPPROVED-NETWORK-001",
  "finding_count": 1,
  "finding_ids": [
    "finding:cff5811cb8c099f7b03c61b09dab0906c33e8942be2de4ddd5cb38fe798e56eb"
  ],
  "coverage": "STATIC_COMPLETE_FOR_TARGET_RULE",
  "runtime_confirmed": false,
  "degradations": [],
  "exit_code": 0
}
```

完整零目标结果：

```json
{
  "schema_version": "scan-summary/example-v0",
  "scan_id": "scan:example-negative",
  "state": "COMPLETE_NO_TARGET_FINDING",
  "artifact_sha256": "b9279ea2d5023b4f8f5dbcf6cfbb29827907bb8d1740c6476c62ed262db4e9ef",
  "rule_id": "ANDROID-DEVICE-ID-UNAPPROVED-NETWORK-001",
  "finding_count": 0,
  "finding_ids": [],
  "coverage": "STATIC_COMPLETE_FOR_TARGET_RULE",
  "runtime_confirmed": false,
  "exit_code": 0
}
```

不完整结果：

```json
{
  "schema_version": "scan-summary/example-v0",
  "scan_id": "scan:example-incomplete",
  "state": "INCOMPLETE",
  "finding_count": null,
  "finding_ids": null,
  "coverage": "NOT_COMPLETE",
  "failure_class": "ANALYSIS",
  "reason_code": "ANALYZER_RESULT_MISSING",
  "exit_code": 4
}
```

对于 `UNSUPPORTED` 和 `INCOMPLETE`，`finding_count` 必须为 `null` 而不是 `0`，以阻止调用方把未裁决结果当作完整零目标结果。

### External dependencies

| Dependency | Use in this slice | Required behavior |
|---|---|---|
| Local filesystem | 读取 APK/策略，暂存和发布结果 | 只读样本、拒绝覆盖、发布前校验、失败可观察 |
| Local authorization source | 提供可审计授权声明 | 不访问远程身份或法务系统；首版只校验本地声明 |
| Local Android analysis platform | 提供固定平台语义 | 版本和摘要进入扫描身份；缺失或失配不得静默降级 |
| Local program-analysis runtime | 产生路径或显式完整空结果 | 无网络、受时限和资源边界约束 |
| Local readable-view runtime | 提供非权威代码视图 | 失败不得改变 Finding Core |
| System clock | 审计时间和授权有效期 | 不进入稳定 Finding Core 身份 |

运行时不得依赖云服务、LLM、动态设备、生产凭据或真实业务网络。

## 7. State changes

### Request lifecycle

```mermaid
flowchart LR
    RR["REQUEST_RECEIVED"] --> V["身份、参数、授权预检"]
    V -->|"失败"| RJ["REQUEST_REJECTED<br/>exit 2；无 scan_id"]
    V -->|"通过"| SA["SCAN_ACCEPTED<br/>分配 scan_id"]
```

`REQUEST_REJECTED` 是 CLI 请求结果，不是扫描终态。只有 `SCAN_ACCEPTED` 后的流程才适用四种扫描终态。

### Scan lifecycle

```mermaid
flowchart LR
    A["ACCEPTED"] --> P["PROFILE_CHECK"]
    P -->|"超出支持画像"| U["UNSUPPORTED"]
    P -->|"支持"| N["ANALYZING"]
    N --> C["COMPLETION_CHECK"]
    C -->|"失败或证据不足"| I["INCOMPLETE"]
    C -->|"完整"| E["EVIDENCING"]
    E --> D["DECIDING"]
    D -->|"有完整路径"| R["RENDERING"]
    D -->|"完整零路径"| R
    R -->|"视图降级可回退"| B["REPORTING / PUBLISHING"]
    R -->|"最低报告失败"| I
    B -->|"发布成功且有 Finding"| F["COMPLETE_FINDINGS"]
    B -->|"发布成功且零目标 Finding"| Z["COMPLETE_NO_TARGET_FINDING"]
    B -->|"发布失败"| I
```

### State invariants

1. 四个终态互斥，已接受扫描只能有一个最终终态。
2. `COMPLETE_NO_TARGET_FINDING` 必须同时具备分析成功、显式完成证据和目标规则零路径；仅“没有结果文件”不满足。
3. `UNSUPPORTED` 和 `INCOMPLETE` 的 Finding 数为未知 `null`，不得为 `0`。
4. `INCOMPLETE.failure_class` 必须区分 `ENVIRONMENT`、`ANALYSIS` 或 `PRODUCT_INTERNAL`。
5. `COMPLETE_FINDINGS` 的 Finding Core 在报告和视图生成前已经冻结。
6. 可读视图降级只增加限制记录，不改变 Finding、证据等级、严重性或扫描覆盖状态。
7. 同一输入重放产生新的 `scan_id` 和运行遥测，但稳定的 Artifact、Evidence、Path 和 Finding 身份不变。
8. 每次重放使用新的空输出目录，不修改此前已发布结果。
9. 终态摘要必须在其引用的最低输出全部校验通过后发布；调用方不得把暂存内容当成完成结果。

## 8. Outputs and evidence

### Minimum user-visible output bundle

以下是用户可见语义结构；精确目录名、Schema 和提交协议由系统设计冻结。

```text
<output-directory>/
  scan-summary.json
  artifact-manifest.json
  authorization-receipt.json
  scan-profile-manifest.json
  run-metadata.json
  report/
    report.json
    report.html
  evidence/
    analysis-completion.json
    analysis.log
    ...
```

`COMPLETE_FINDINGS` 还必须具有：

```text
  evidence/
    finding-core.json
    taint-path.json
    dex-anchors.json
    network-binding.json
    readable-view/
      ...
```

### Output matrix by terminal state

| Output or evidence | `COMPLETE_FINDINGS` | `COMPLETE_NO_TARGET_FINDING` | `UNSUPPORTED` | `INCOMPLETE` |
|---|---:|---:|---:|---:|
| Artifact and authorization identity | Required | Required | Required | Required when obtainable |
| Profile/config/tool identity | Required | Required | Required | Required when obtainable |
| Terminal summary | Required | Required | Required | Required unless publication itself is the failure |
| JSON/HTML status report | Required | Required | Required | Required unless minimum report/publication failed |
| Explicit analysis-completion evidence | Required | Required | Not applicable | Present if available; must not claim complete |
| Finding Core | Required | Forbidden | Forbidden | Forbidden |
| Full Source–Sink and DEX anchors | Required | Forbidden | Forbidden | Forbidden as accepted Finding evidence |
| Explicit zero-target result | Forbidden | Required | Forbidden | Forbidden |
| Unsupported feature list | Not applicable | Not applicable | Required | Optional |
| Failure class and reason code | Not applicable | Not applicable | Not applicable | Required |
| Static-versus-runtime disclosure | Required | Required | Required | Required |
| Replay inputs and checksums | Required | Required | Required | Required when obtainable |

### Finding report content

主成功报告必须同时包含：

- 漏洞描述、影响和触发条件；
- `E3`、置信度、证据充分性和 `STATIC_COMPLETE_FOR_TARGET_RULE`；
- Source、全部关键传播节点、Sink 和非允许端点；
- 每个关键节点的 DEX 方法描述符、指令偏移和证据引用；
- 固定 Sanitizer 策略的评估结果或无法评估的限制；
- Finding、Path、Evidence、APK、DEX、签名、规则、配置和工具身份；
- Java 风格可读视图及其非权威声明；
- 无法生成可读视图时的中间表示或 DEX 回退；
- 固定模板修复建议：受影响方法、坏模式、安全模式，以及停止不必要的设备标识采集或阻断其进入非允许网络写入的具体动作；
- 复测条件：修复 APK 对同一规则完整分析后必须为 `COMPLETE_NO_TARGET_FINDING`，且不得通过制造 `UNSUPPORTED` 或 `INCOMPLETE` 规避；
- “静态可达不等于运行时已发送”的明确限制。

### Evidence anchors for `FX-001-POSITIVE`

| # | Role | Method | DEX offset |
|---:|---|---|---|
| 1 | Source | `readDeviceIdentifier()` | `0x0002be` |
| 2 | Return propagation | `readDeviceIdentifier()` | `0x0002c6` |
| 3 | Method propagation | `onCreate(Bundle)` | `0x000316` |
| 4 | Method propagation | `forwardToNetwork(String)` | `0x0002f0` |
| 5 | Type conversion propagation | `transmit(String)` | `0x000364` |
| 6 | Sink | `transmit(String)` | `0x000374` |

现有证据入口：

- [EXP-001 实验验收报告](EXP-001/EXP-001-report.md)
- [实验 manifest](EXP-001/experiment-manifest.json)
- [规范化运行摘要](EXP-001/normalized/run-summary.json)
- [Finding Core](EXP-001/normalized/finding-core.json)
- [Taint Path](EXP-001/normalized/taint-path.json)
- [网络绑定证据](EXP-001/normalized/network-binding-evidence.json)
- [JSON 样例报告](EXP-001/report/EXP-001-report.json)
- [HTML 样例报告](EXP-001/report/EXP-001-report.html)

## 9. Given/When/Then acceptance tests

这些用例定义本场景的可验收行为。`04_acceptance_plan.md` 将补齐执行环境、Fixture 生成、命令、证据路径和状态，不改变这里的场景语义。

| Criterion ID | Given | When | Then | Trace |
|---|---|---|---|---|
| `VS-AC-001` | `FX-001-POSITIVE`、匹配授权、显式空允许列表、固定 profile 和空输出目录 | 执行目标 CLI 三次，每次使用新目录 | 每轮退出 `0`、终态 `COMPLETE_FINDINGS`、恰好 1 个 E3；Finding/Path/Core 身份相同，run/scan 身份允许不同 | `CAP-002`–`CAP-007`；`PB-AC-003`、`PB-AC-006` |
| `VS-AC-002` | `VS-AC-001` 的任一结果 | 解析 Artifact、Finding 及其 evidence references | 报告含 APK、DEX、签名、规则和配置摘要；6/6 关键节点均解析到相同 APK/DEX 的精确指令；Source、传播、Sink 和端点绑定完整 | `CAP-001`、`CAP-003`、`CAP-005`；`PB-AC-002`、`PB-AC-005`、`PB-AC-008` |
| `VS-AC-003` | `VS-AC-001` 的 JSON/HTML 报告 | 目标研发离线打开报告 | 两种格式均能回答问题、证据、位置、修复、复测，并明确 `runtime_confirmed = false`；引用无断链 | `CAP-005`、`CAP-006`；`PB-AC-008` |
| `VS-AC-004` | `FX-002-NEGATIVE` 和完整成功标记 | 执行目标 CLI 三次 | 每轮退出 `0`、终态 `COMPLETE_NO_TARGET_FINDING`、Finding 数 `0`；报告只说“该规则未发现”，不说 APK 安全 | `CAP-002`、`CAP-004`、`CAP-007`；`PB-AC-004`、`PB-AC-007` |
| `VS-AC-005` | `FX-003-NO-AUTH` | 执行目标 CLI | 退出 `2`，输出 `AUTH_REQUIRED`，无 `scan_id`、无核心分析进程、无 Finding | `CAP-001`；`PB-AC-001` |
| `VS-AC-006` | `FX-004-AUTH-MISMATCH` | 执行目标 CLI | 退出 `2`，输出 `AUTH_ARTIFACT_MISMATCH`，无核心分析进程，且实际 APK hash 被记录或回显 | `CAP-001`；`PB-AC-001`、`PB-AC-002` |
| `VS-AC-007` | 缺失允许列表，或未显式确认的空列表 | 执行目标 CLI | 退出 `2`、`INPUT_ALLOWLIST_REQUIRED`，不把缺失输入当成空列表 | `CAP-001`、`CAP-002` |
| `VS-AC-008` | 已有文件的输出目录 | 执行目标 CLI | 退出 `2`、`INPUT_OUTPUT_NOT_EMPTY`，既有文件逐字节不变 | `CAP-007` |
| `VS-AC-009` | `FX-005-UNSUPPORTED` | 执行目标 CLI | 退出 `3`、终态 `UNSUPPORTED`、Finding 数 `null`，报告列出至少一个 `SUPPORT_*` 原因且不含安全结论 | `CAP-001`–`CAP-007`；`PB-AC-012` |
| `VS-AC-010` | `FX-006-ANALYZER-FAIL`：进程码为 0 但含致命日志 | 执行目标 CLI | 退出 `4`、终态 `INCOMPLETE`、`failure_class = ANALYSIS`、`ANALYZER_FATAL_LOG`、Finding 数 `null` | `CAP-004`、`CAP-007`；`PB-AC-007` |
| `VS-AC-011` | 无结果 XML的两次运行：一次有可验证零结果完成标记，一次无完成标记 | 分别执行目标 CLI | 前者为 `COMPLETE_NO_TARGET_FINDING` 且 Finding 数 `0`；后者为 `INCOMPLETE / ANALYZER_RESULT_MISSING` 且 Finding 数 `null` | `CAP-004`、`CAP-007`；`PB-AC-004`、`PB-AC-007` |
| `VS-AC-012` | `FX-007-TIMEOUT` | 核心阶段超过 10 分钟总上限或阶段期限 | 进程被终止，退出 `4`、`INCOMPLETE / ANALYZER_TIMEOUT`，不发布 Finding | `CAP-007`；`PB-AC-007`、`PB-AC-010` |
| `VS-AC-013` | 同一分析失败分别由 Worker/磁盘环境故障和产品报告校验故障触发 | 执行目标 CLI | 前者为 `failure_class = ENVIRONMENT`，后者为 `PRODUCT_INTERNAL`；二者均为 `INCOMPLETE` 且有不同 reason code | `CAP-007`；`PB-AC-007` |
| `VS-AC-014` | `FX-008-VIEW-FAIL` 和已成立的正例 Finding | 注入可读视图失败 | 仍为 `COMPLETE_FINDINGS`；Finding ID、Core hash 和 E3 不变；报告记录 `RENDER_READABLE_VIEW_FAILED` 并提供回退视图 | `CAP-004`、`CAP-005`；`PB-AC-009` |
| `VS-AC-015` | `FX-001-POSITIVE` 和冻结资源 profile | 执行正式扫描 | 无外部网络访问，并发 `1`、线程不超过 `4`、堆不超过 `8 GiB`、墙钟不超过 `10` 分钟 | `CAP-007`；`PB-AC-010` |
| `VS-AC-016` | 3 名未参与设计的目标 Android 研发和同一主成功报告 | 分别给每人 5 分钟独立阅读 | 3/3 正确说出敏感数据、Source/Sink 位置、应修改的行为和复测通过条件 | `CAP-003`、`CAP-005`、`CAP-006`；`PB-AC-011` |
| `VS-AC-017` | `FX-009-ALLOWED-ENDPOINT` | 使用包含 `collector.invalid` 的允许列表执行目标 CLI | 退出 `0`、`COMPLETE_NO_TARGET_FINDING`、Finding 数 `0`；报告说明端点被允许列表排除，不声称 APK 安全 | `CAP-002`、`CAP-004`；`PB-AC-004` |
| `VS-AC-018` | 存在但不可解析、校验失败或依赖无法解析的 scan profile | 执行目标 CLI | 退出 `4`、`INCOMPLETE / ANALYZER_PROFILE_INVALID`、Finding 数 `null`，且不使用隐式默认 profile | `CAP-004`、`CAP-007`；`PB-AC-007` |

### Independent demo

不依赖未来能力的最小演示顺序：

1. 对 `FX-001-POSITIVE` 执行 CLI，展示 `COMPLETE_FINDINGS`、一个 E3、六个 DEX 锚点和 JSON/HTML 修复报告；
2. 对 `FX-002-NEGATIVE` 执行 CLI，展示有完整完成证据的 `COMPLETE_NO_TARGET_FINDING`；
3. 去掉授权后再次调用，展示分析器未启动和退出码 `2`；
4. 注入“退出码 0 但致命日志”，展示 `INCOMPLETE` 而不是零目标结果；
5. 破坏可读视图，展示 Finding Core 不变及 DEX/中间表示回退。

该演示不需要动态设备、LLM、Native 工具、图数据库、Web 前端或多租户平台。

## 10. Deferred scenarios

以下场景明确延后，不得成为 `SCN-001` 的完成条件：

1. 动态执行 APK、捕获真实网络请求或证明运行时外传；
2. 使用 LLM 解释、生成或裁决 Finding；
3. Native/JNI、Flutter、React Native 和其他跨语言数据流；
4. Multi-dex、混淆、反射、ICC、动态加载和动态端点的完整支持；
5. 更多 Source、Sink、漏洞类型、规则组合或通用安全结论；
6. 修复后扫描与历史 Finding 的自动关联、趋势和基线管理；
7. Web 上传、队列、多租户 SaaS、RBAC、计费和协作；
8. 图数据库、全文搜索、长期样本治理和跨扫描关联；
9. 自动源码修改、补丁生成或代码仓库提交；
10. 远程授权系统、法务系统或企业资产系统集成；
11. 生产凭据、真实业务接口、短信、支付或第三方资源验证；
12. 多平台部署矩阵和高并发性能扩展。

## Vertical Slice Gate

状态：**Passed**

文档契约自检：

- **Pass**：一个主场景贯穿 CLI 输入、授权、身份、分析、证据、裁决、视图、报告和终态发布；
- **Pass**：主正例与负例使用已有、可重放、具有固定 hash 的真实 APK Fixture；
- **Pass**：请求拒绝、环境失败、分析失败、产品内部失败和不支持输入可由状态、class、reason code 与退出码区分；
- **Pass**：每个主流程步骤均有 `RESP-*` 责任标识，可在系统设计中映射到组件和数据契约；
- **Pass**：场景可以在不依赖任何延期能力的情况下独立演示；
- **Pass**：不存在阻塞本文档接受的未知。

接受记录：

- 产品负责人于 2026-07-24 明确确认 `SCN-001`；
- `DEC-003` 接受 `DEC-002` 的场景提议；
- `RESP-*` 到组件、最终 Schema、隔离配置和发布协议由 `03_system_design.md` 单独拥有。

尚未发生的事情：

- `FX-005` 家族及故障注入语义已在验收计划中冻结，派生文件 hash 待执行前生成并写入 Fixture manifest；
- CLI 与产品实现尚不存在，本文中的命令和结果是目标行为；
- Acceptance Plan 已接受且最终 readiness 已通过；当前可交接到 Spec-Kit，但实现 Gate 尚未达到。

Blocking unknowns：无。  
`TBD-NONBLOCKING`：最终 CLI 二进制名、`FX-005` identity、故障注入机制、授权签名机制、精确 Android platform 策略。

本场景已冻结；下游设计变化不得静默修改这里的状态、退出码、失败语义或验收标准。
