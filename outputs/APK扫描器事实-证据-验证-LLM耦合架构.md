# APK 扫描器事实—证据—验证—LLM 耦合架构

版本：1.0  
日期：2026-07-24  
关联文档：《APK 自动化安全扫描器产品验收与技术选型》

---

## 1. 架构结论

推荐采用：

> **中央工作流编排 + 不可变证据契约 + 隔离式分析 Worker + 确定性裁决内核 + 可替换展示/验证/解释插件。**

四类核心组件之间不直接互相调用。

- FlowDroid/Soot 只产生静态程序事实和 source–sink 路径；
- JADX 只接收证据锚点并产生可读代码视图；
- 动态分析只执行受约束的验证任务并返回运行时观察；
- LLM 只读取已裁决 finding 和有限证据切片，产生解释、研判建议和修复建议；
- 只有确定性的 Finding/Confidence Engine 有权创建或更新漏洞结论与证据等级。

架构最重要的不是“把四个工具串起来”，而是限制每个工具的控制权：

| 组件 | 可以做什么 | 不能做什么 |
|---|---|---|
| FlowDroid/Soot Adapter | 产生调用图、污点路径、分析覆盖和失败状态 | 生成研发文案、直接发布漏洞 |
| Deterministic Rule Engine | 根据程序事实创建 Finding Core | 使用大模型猜测作为事实 |
| Confidence Engine | 按固定策略计算 E0–E4 | 接受 LLM 自由修改置信度 |
| JADX Renderer | 把指定方法渲染为 Java 风格伪源码 | 创建 source–sink 路径、改变漏洞结论 |
| Dynamic Validator | 返回 observed/not_observed/inconclusive 及证据 | 因一次未触发就证明漏洞不存在 |
| LLM Gateway | 解释、修复建议、误报复核建议 | 修改 Finding Core、证据、严重性或 E 级别 |
| Report Composer | 合并事实、视图、观察和文案 | 在缺少事实时补写结论 |

### 1.1 核心耦合点

整个系统只允许通过四个稳定对象耦合：

```text
Artifact       被扫描 APK 的身份和内容摘要
Evidence       可回到 APK 或运行环境的不可变事实
FindingCore    确定性引擎给出的漏洞核心结论
Narrative      面向研发的解释和建议，不拥有裁决权
```

### 1.2 推荐部署形态

- FlowDroid/Soot：独立 JVM Worker，建议单 APK 单进程或有限任务后回收；
- JADX：独立 Renderer Worker，按需渲染相关方法；
- 动态分析：独立 Emulator/Device Pool；
- LLM：独立 Gateway，默认无工具权、无控制面权限；
- Orchestrator：唯一工作流状态所有者；
- Evidence Store：唯一事实来源；
- Report Composer：只读聚合。

这使任一工具可升级或替换，而不改变其他组件的业务逻辑。

---

## 2. 架构原则

### P1：裁决与表达分离

Finding Core 与研发文案分开存储。

```text
FindingCore = 确定性结论
Narrative   = 对该结论的可替换表达
```

即使 LLM 不可用，系统仍能通过固定模板发布完整报告。

### P2：原始事实与派生事实分离

原始事实：

- APK SHA-256；
- DEX 文件及方法；
- 指令偏移；
- Manifest 节点；
- 资源值；
- ELF 地址；
- 动态网络包、Hook 事件、文件变化和日志。

派生事实：

- 调用边；
- 污点边；
- source–sink 路径；
- Sanitizer 缺失；
- 规则命中；
- 证据等级。

每个派生事实必须保存：

- 由哪个引擎产生；
- 引擎版本；
- 配置摘要；
- 依赖哪些上游证据；
- 产生时间；
- 完整或部分状态。

### P3：所有跨组件契约版本化

不传递 FlowDroid 内部 Java 对象、JADX AST 或 Frida 原始对象。

跨组件只使用版本化 JSON/Protobuf：

```text
artifact-manifest/v1
static-analysis-result/v1
taint-path/v1
code-view/v1
dynamic-validation-request/v1
dynamic-observation/v1
finding-core/v1
narrative/v1
```

### P4：证据不可变，结论用版本替代

- Evidence 只追加，不原地修改；
- Finding 修改时创建新版本；
- 新版本通过 `supersedes` 指向旧版本；
- 报告展示当前有效版本；
- 审计可以重放任意历史扫描。

### P5：严重性与置信度正交

```text
severity   漏洞一旦成立，影响有多大
confidence 当前证据对“漏洞成立”的支持有多强
```

例如：

- `critical + E2`：影响很高，但需要验证；
- `medium + E4`：影响中等，但已动态确认。

两者不能合并成一个模糊分数。

### P6：动态未观察到不等于静态路径不存在

动态结果只有三种：

```text
OBSERVED
NOT_OBSERVED
INCONCLUSIVE
```

`NOT_OBSERVED` 必须同时带覆盖信息，不能自动把 E3 降为误报。

### P7：反编译文本属于不可信展示数据

APK 内的字符串、类名、注释和资源都可能包含针对 LLM 的提示注入内容。系统必须把反编译文本作为引用数据，而不是指令。

---

## 3. 逻辑架构

```mermaid
flowchart TB
    Client["上传端 / CI"] --> API["Scan API"]
    API --> Orch["Scan Orchestrator"]
    Orch --> Queue["持久任务队列"]

    Queue --> Normalize["Artifact Normalizer"]
    Queue --> Static["FlowDroid/Soot Worker"]
    Queue --> Native["Native Worker"]
    Queue --> Render["JADX Renderer"]
    Queue --> Dynamic["Dynamic Validator Pool"]
    Queue --> LLM["LLM Gateway"]

    Normalize --> Blob["对象存储"]
    Normalize --> Evidence["Evidence Store"]
    Static --> Evidence
    Native --> Evidence
    Render --> Evidence
    Dynamic --> Evidence

    Evidence --> Decision["Finding/Confidence Engine"]
    Decision --> Findings["Finding Store"]
    Findings --> LLM
    Evidence --> LLM
    LLM --> Narrative["Narrative Store"]

    Evidence --> Report["Report Composer"]
    Findings --> Report
    Narrative --> Report
    Report --> Output["JSON / HTML / PDF"]

    Registry["规则、Source/Sink、摘要、知识与版本注册中心"] --> Static
    Registry --> Decision
    Registry --> Dynamic
    Registry --> LLM
```

### 3.1 为什么使用中央编排

业务流程由 Orchestrator 控制，不采用完全自由的事件编舞。

原因：

- 扫描状态需要明确；
- 动态验证是否执行需要策略决策；
- LLM 是否允许接收代码需要隐私策略；
- 超时、重试和降级必须统一；
- 需要按同一配置重放；
- 验收需要证明每个阶段实际完成。

事件和队列用于派发工作及返回结果，不用于让各组件自行决定业务流程。

### 3.2 Orchestrator 的职责

Orchestrator 只负责：

- 维护扫描状态机；
- 计算任务依赖；
- 发出幂等任务；
- 执行超时、重试和取消；
- 校验产物 schema；
- 把产物注册到 Evidence Store；
- 调用确定性决策；
- 决定是否安排动态验证与 LLM 解释；
- 发布最终报告版本。

Orchestrator 不负责：

- 自己分析代码；
- 自己判定 source–sink；
- 自己生成修复内容；
- 拼接不带来源的证据。

---

## 4. 物理部署与隔离

```mermaid
flowchart LR
    subgraph Control["控制面"]
        API["Scan API"]
        O["Orchestrator"]
        DB["PostgreSQL"]
        Q["Durable Queue"]
        R["Rule/Model Registry"]
    end

    subgraph StaticZone["无外网静态分析区"]
        N["Normalizer"]
        F["FlowDroid/Soot JVM"]
        J["JADX Worker"]
        G["Ghidra Worker"]
    end

    subgraph DynamicZone["受控网络动态区"]
        D["AVD / Device Pool"]
        P["Frida / ADB / Proxy"]
    end

    subgraph AIZone["AI 隔离区"]
        L["LLM Gateway"]
        K["Approved Knowledge"]
    end

    B["Object Storage"]:::store

    API --> O
    O --> Q
    Q --> N
    Q --> F
    Q --> J
    Q --> G
    Q --> D
    Q --> L
    N --> B
    F --> B
    J --> B
    G --> B
    P --> B
    O --> DB
    R --> O
    K --> L

    classDef store fill:#eef,stroke:#446;
```

### 4.1 静态分析 Worker

APK 是不可信输入。Worker 应：

- 非特权运行；
- 只读根文件系统；
- 独立临时卷；
- 默认无外网；
- CPU、内存、磁盘、进程和文件数限额；
- 超时后杀死整个进程组；
- 不复用来自不同租户的临时目录；
- 不加载 APK 中的主机可执行文件；
- 分析完成后销毁任务环境。

FlowDroid/Soot 常见特征是单次分析内存较大、运行时间不稳定，并存在 JVM 级共享状态风险。建议：

- 每个 APK 使用独立 JVM 进程；
- 或 Worker 完成少量任务后强制回收；
- Orchestrator 不以内嵌库方式长期持有 Soot 全局状态；
- 原始 stdout/stderr 和退出状态作为扫描工件保存。

### 4.2 JADX Renderer

JADX 单独部署的好处：

- 渲染失败不影响静态 finding；
- 可以独立升级；
- 可以按方法而不是全 APK 渲染；
- 可以缓存；
- 不把伪源码 AST 传回核心裁决器。

缓存键：

```text
artifact_sha256
+ jadx_version
+ jadx_config_digest
+ method_descriptor
```

### 4.3 动态分析区

动态区必须与生产网络隔离：

- 每次任务使用干净快照；
- 设备镜像、API Level、root 状态和 CA 配置固定；
- 只允许受控 DNS 和代理出口；
- 默认阻断内网地址、云元数据地址和控制面；
- 记录所有网络、文件、日志和 Hook 事件；
- 任务结束恢复快照；
- 样本之间不共享应用数据。

### 4.4 LLM Gateway

LLM Gateway 不应拥有：

- APK 下载权限；
- 数据库写权限；
- Orchestrator 控制权限；
- 执行 Shell/Frida/ADB 的权限；
- 自由访问外部网络的权限；
- 修改规则库的权限。

它只获得一次性、最小化的 `ExplanationBundle`。

---

## 5. 存储架构

### 5.1 权威存储

建议：

| 存储 | 内容 | 是否权威 |
|---|---|---:|
| 对象存储 | APK、原始引擎输出、Jimple、Smali、代码视图、PCAP、截图、Hook 日志 | 是 |
| PostgreSQL | Scan、Artifact、Evidence 索引、Finding 版本、Provenance、状态机 | 是 |
| 图查询读模型 | 调用图、污点图和交互式浏览 | 否，可重建 |
| 搜索索引 | 报告全文和代码搜索 | 否，可重建 |
| LLM 向量索引 | 已批准知识和脱敏 finding | 否，可重建 |

不要把图数据库或向量数据库作为唯一事实源。

### 5.2 Evidence ID

Evidence ID 建议内容寻址：

```text
evidence_id =
sha256(
  schema_version
  + artifact_sha256
  + evidence_type
  + canonical_anchor
  + canonical_payload
  + producer_digest
)
```

优点：

- 重复运行结果可去重；
- 引擎输出被改动时 ID 改变；
- LLM 引用可以机器校验；
- 审计可检查证据是否被替换。

### 5.3 DEX Anchor

统一锚点格式示例：

```text
dex://<apk-sha256>/classes2.dex/
Lcom/example/DeviceInfo;->readId()Ljava/lang/String;@0x0012
```

Manifest：

```text
manifest://<apk-sha256>/application/activity[
  @android:name="com.example.DeepLinkActivity"
]/@android:exported
```

Native：

```text
elf://<apk-sha256>/lib/arm64-v8a/libsecure.so/
function@0x000000000001a2c0
```

Dynamic：

```text
runtime://<scan-id>/<device-snapshot-digest>/
network-flow/<observation-id>
```

---

## 6. 核心数据契约

### 6.1 Artifact Manifest

```json
{
  "schema_version": "artifact-manifest/v1",
  "artifact_id": "apk:sha256:<digest>",
  "sha256": "<digest>",
  "size_bytes": 12345678,
  "package_name": "com.example.app",
  "version_code": "100",
  "version_name": "1.0.0",
  "signers": [
    {
      "certificate_sha256": "<digest>",
      "schemes": ["v2", "v3"]
    }
  ],
  "dex_files": [
    {
      "name": "classes.dex",
      "sha256": "<digest>"
    }
  ],
  "native_files": [],
  "normalizer": {
    "name": "artifact-normalizer",
    "version": "1.0.0",
    "config_digest": "<digest>"
  }
}
```

### 6.2 Taint Path

FlowDroid Adapter 必须把内部对象转换为稳定契约。

```json
{
  "schema_version": "taint-path/v1",
  "path_id": "tp:<digest>",
  "scan_id": "scan:<id>",
  "artifact_sha256": "<digest>",
  "producer": {
    "name": "flowdroid-adapter",
    "version": "<pinned-version>",
    "engine_digest": "<digest>",
    "config_digest": "<digest>",
    "android_platform_digest": "<digest>",
    "source_sink_spec_digest": "<digest>",
    "summary_pack_digest": "<digest>"
  },
  "source": {
    "rule_id": "SOURCE-DEVICE-ID",
    "anchor_id": "ev:<digest>",
    "labels": ["PII.DEVICE_IDENTIFIER"]
  },
  "nodes": [
    {
      "sequence": 0,
      "anchor_id": "ev:<digest>",
      "statement_digest": "<digest>",
      "edge_from_previous": "SOURCE"
    },
    {
      "sequence": 1,
      "anchor_id": "ev:<digest>",
      "statement_digest": "<digest>",
      "edge_from_previous": "RETURN_TO_CALLER"
    }
  ],
  "sink": {
    "rule_id": "SINK-NETWORK",
    "anchor_id": "ev:<digest>",
    "labels": ["EXTERNAL.NETWORK"]
  },
  "analysis": {
    "static_reachable": true,
    "path_complete": true,
    "contains_reflection_edge": false,
    "contains_phantom_method": false,
    "callback_edges": 1,
    "icc_edges": 0,
    "sanitizer_state": "NONE_FOUND",
    "limitations": []
  }
}
```

### 6.3 Code View

```json
{
  "schema_version": "code-view/v1",
  "code_view_id": "cv:<digest>",
  "artifact_sha256": "<digest>",
  "producer": {
    "name": "jadx-renderer",
    "version": "<pinned-version>",
    "config_digest": "<digest>"
  },
  "requested_anchor_ids": ["ev:<digest>"],
  "method_descriptor": "Lcom/example/DeviceInfo;->readId()Ljava/lang/String;",
  "language": "java-like-pseudocode",
  "mapping": {
    "confidence": "METHOD_EXACT_OFFSET_APPROXIMATE",
    "dex_anchor_id": "ev:<digest>",
    "display_start_line": 12,
    "display_end_line": 18
  },
  "content_object_ref": "object://<digest>",
  "decompilation_warnings": []
}
```

`display_start_line` 只能用于界面定位，不能成为 Finding 稳定 ID 或原始源码行号。

映射置信度建议：

```text
EXACT_INSTRUCTION
METHOD_EXACT_OFFSET_APPROXIMATE
METHOD_ONLY
UNMAPPED
```

### 6.4 Finding Core

```json
{
  "schema_version": "finding-core/v1",
  "finding_id": "finding:<stable-id>",
  "version": 3,
  "supersedes": "finding:<stable-id>@2",
  "scan_id": "scan:<id>",
  "rule_id": "ANDROID-PII-EXFILTRATION-001",
  "rule_version": "2026.07.1",
  "decision_owner": {
    "component": "deterministic-finding-engine",
    "version": "1.0.0",
    "policy_digest": "<digest>"
  },
  "title_key": "pii_exfiltration_unknown_domain",
  "severity": {
    "rating": "high",
    "cvss_version": "4.0",
    "cvss_vector": "<complete-vector>"
  },
  "evidence_level": "E3",
  "confidence": "high",
  "verdict": "HIGH_CONFIDENCE_STATIC",
  "evidence_refs": [
    "tp:<digest>",
    "ev:<digest>"
  ],
  "runtime_status": "NOT_REQUESTED",
  "coverage_status": "STATIC_COMPLETE",
  "limitations": []
}
```

禁止在该对象中出现：

- LLM 自由文本；
- 无证据引用的事实；
- JADX 展示行号作为唯一位置；
- 未经确定性策略计算的 E 级别。

### 6.5 Dynamic Validation Request

动态任务由规则模板和现有证据编译产生。

```json
{
  "schema_version": "dynamic-validation-request/v1",
  "request_id": "dvr:<digest>",
  "finding_id": "finding:<stable-id>",
  "finding_version": 3,
  "artifact_sha256": "<digest>",
  "device_profile": {
    "image_digest": "<digest>",
    "api_level": 35,
    "rooted": true
  },
  "trigger_plan": {
    "template_id": "launch-and-exercise-component/v2",
    "component": "com.example.DeviceActivity",
    "inputs": {}
  },
  "observation_plan": {
    "hook_templates": [
      {
        "template_id": "observe-method-return/v1",
        "target_anchor_id": "ev:<digest>"
      },
      {
        "template_id": "observe-network-body/v1",
        "target_anchor_id": "ev:<digest>"
      }
    ],
    "success_predicate": {
      "type": "CORRELATED_VALUE_REACHES_SINK",
      "source_anchor_id": "ev:<digest>",
      "sink_anchor_id": "ev:<digest>"
    }
  },
  "limits": {
    "max_duration_seconds": 300,
    "max_actions": 200
  },
  "network_policy_id": "dynamic-egress-restricted/v1"
}
```

LLM 不得直接生成并执行任意 Frida JavaScript。需要新增 Hook 时，流程是：

```text
LLM/安全工程师提出候选
→ 离线评审
→ 转换为版本化模板
→ 自动测试
→ 签名发布
→ Orchestrator 才能引用
```

### 6.6 Dynamic Observation

```json
{
  "schema_version": "dynamic-observation/v1",
  "observation_id": "obs:<digest>",
  "request_id": "dvr:<digest>",
  "producer": {
    "name": "android-dynamic-validator",
    "version": "1.0.0",
    "runtime_digest": "<digest>"
  },
  "outcome": "OBSERVED",
  "coverage": {
    "target_component_launched": true,
    "source_hook_hit_count": 1,
    "sink_hook_hit_count": 1,
    "correlation_succeeded": true
  },
  "evidence_refs": [
    "runtime://scan/device/network-flow/obs-1",
    "runtime://scan/device/hook/obs-2"
  ],
  "started_at": "2026-07-24T10:00:00Z",
  "finished_at": "2026-07-24T10:02:10Z",
  "limitations": []
}
```

### 6.7 Narrative

```json
{
  "schema_version": "narrative/v1",
  "narrative_id": "nar:<digest>",
  "finding_id": "finding:<stable-id>",
  "finding_version": 4,
  "producer": {
    "name": "llm-explanation-gateway",
    "model": "<approved-model-id>",
    "prompt_digest": "<digest>",
    "knowledge_digest": "<digest>"
  },
  "claims": [
    {
      "text": "设备标识沿该路径进入网络请求。",
      "evidence_refs": ["tp:<digest>"]
    }
  ],
  "remediations": [
    {
      "text": "如果业务不需要该标识，应删除采集和上传逻辑。",
      "knowledge_refs": ["kb:android-data-minimization:v3"],
      "evidence_refs": ["tp:<digest>"]
    }
  ],
  "triage_suggestion": {
    "value": "LIKELY_TRUE_POSITIVE",
    "binding": false,
    "reasons": [
      {
        "text": "路径完整且不存在未知调用边。",
        "evidence_refs": ["tp:<digest>"]
      }
    ]
  }
}
```

`binding=false` 表明研判建议不能改变 Finding Core。

---

## 7. 工作流与调用时序

### 7.1 完整扫描时序

```mermaid
sequenceDiagram
    participant C as Client
    participant O as Orchestrator
    participant N as Normalizer
    participant S as FlowDroid/Soot
    participant E as Evidence Store
    participant F as Finding Engine
    participant J as JADX Renderer
    participant D as Dynamic Validator
    participant L as LLM Gateway
    participant R as Report Composer

    C->>O: Submit APK + policy
    O->>N: Normalize(artifact, idempotency_key)
    N-->>E: ArtifactManifest + raw anchors
    N-->>O: normalized

    O->>S: Analyze(artifact_ref, config_snapshot)
    S-->>E: Static facts + TaintPath + coverage
    S-->>O: static_analysis_completed

    O->>F: Decide(evidence_snapshot)
    F-->>E: FindingCore E1–E3
    F-->>O: findings_ready

    O->>J: Render(referenced_anchor_ids)
    J-->>E: CodeView

    alt policy requires dynamic validation
        O->>D: DynamicValidationRequest
        D-->>E: DynamicObservation
        O->>F: Recompute(finding, observation)
        F-->>E: New FindingCore version
    end

    O->>L: Explain(ExplanationBundle)
    L-->>O: Narrative candidate
    O->>O: Schema + evidence-ref + policy validation
    O-->>E: Accepted Narrative

    O->>R: Compose(current snapshots)
    R-->>O: Report
    O-->>C: Result + coverage + status
```

### 7.2 快速扫描

快速扫描可以跳过：

- 全程序污点分析；
- 动态验证；
- LLM。

但报告必须显示：

```text
scan_mode = QUICK
dataflow_coverage = NOT_RUN
dynamic_coverage = NOT_RUN
narrative_mode = TEMPLATE
```

### 7.3 深度扫描的依赖 DAG

```mermaid
flowchart LR
    A["Normalize"] --> B["Manifest/Resource Rules"]
    A --> C["FlowDroid/Soot"]
    A --> D["Native Inventory"]
    B --> E["Finding Core"]
    C --> E
    D --> E
    E --> F["Referenced JADX Views"]
    E --> G{"Dynamic policy"}
    G -->|required| H["Dynamic Validation"]
    G -->|skip| I["Confidence Finalize"]
    H --> I
    F --> J["Explanation Bundle"]
    I --> J
    J --> K["LLM or Template Narrative"]
    K --> L["Report"]
```

并行关系：

- Manifest/资源规则、DEX 分析和 Native 清单可以并行；
- JADX 完整反编译不是 FlowDroid 前置条件；
- LLM 必须等待 Finding Core；
- 动态验证必须等待静态 finding 和验证模板；
- 报告必须等待置信度最终化，但不必因 LLM 失败而等待。

---

## 8. 状态机

```mermaid
stateDiagram-v2
    [*] --> RECEIVED
    RECEIVED --> NORMALIZED
    NORMALIZED --> STATIC_RUNNING
    STATIC_RUNNING --> STATIC_READY
    STATIC_RUNNING --> PARTIAL_STATIC: timeout / parser failure
    STATIC_READY --> CORE_DECIDED
    PARTIAL_STATIC --> CORE_DECIDED: publish partial facts
    CORE_DECIDED --> RENDERING
    RENDERING --> VIEWS_READY
    RENDERING --> VIEWS_PARTIAL: jadx failure
    VIEWS_READY --> VALIDATION_PLANNED
    VIEWS_PARTIAL --> VALIDATION_PLANNED
    VALIDATION_PLANNED --> DYNAMIC_RUNNING: requested
    VALIDATION_PLANNED --> CONFIDENCE_FINAL: skipped
    DYNAMIC_RUNNING --> CONFIDENCE_FINAL
    DYNAMIC_RUNNING --> DYNAMIC_INCONCLUSIVE
    DYNAMIC_INCONCLUSIVE --> CONFIDENCE_FINAL
    CONFIDENCE_FINAL --> NARRATIVE_RUNNING
    NARRATIVE_RUNNING --> NARRATIVE_READY
    NARRATIVE_RUNNING --> TEMPLATE_FALLBACK: llm unavailable/rejected
    NARRATIVE_READY --> PUBLISHED
    TEMPLATE_FALLBACK --> PUBLISHED
    PUBLISHED --> [*]
```

状态规则：

- `PARTIAL_STATIC` 不能转成 `NO_FINDINGS_SAFE`；
- `VIEWS_PARTIAL` 不改变已成立的 Finding Core；
- `DYNAMIC_INCONCLUSIVE` 保留原静态等级，并附加限制；
- LLM 输出被拒绝时走模板报告；
- 所有终态报告必须包含覆盖状态。

---

## 9. 置信度耦合策略

置信度由确定性策略计算。

| 当前状态 | 新证据 | 允许变化 |
|---|---|---|
| E1 线索 | 局部调用和规则条件成立 | E2 |
| E2 潜在 | 完整 source–sink、无关键未知边 | E3 |
| E2 潜在 | 动态完整观察 Source 与 Sink 的关联值 | E4 |
| E3 高置信静态 | 动态关联成功 | E4 |
| E3 高置信静态 | 动态未触发，覆盖不足 | 保持 E3，标记 not observed |
| E3 高置信静态 | 发现路径依赖错误或有效 Sanitizer | 新建版本，进入 disputed/review |
| 任意 | LLM 认为是误报 | 不自动变化，只生成非约束建议 |

### 9.1 E4 的最低条件

E4 需要：

- 设备和镜像可回溯；
- 触发步骤可重放；
- Source 与 Sink 均被观察；
- 能证明是同一数据或可验证派生值；
- Hook、网络、文件或日志证据有时间线；
- 运行时证据引用可解析；
- 动态 Worker 与模板版本固定。

仅看到 Sink API 被调用，不足以确认 source–sink 流。

### 9.2 LLM 误报辅助

LLM 可以输出：

```text
LIKELY_TRUE_POSITIVE
LIKELY_FALSE_POSITIVE
NEEDS_CONTEXT
```

但只能进入 `triage_suggestion`。自动处置必须由确定性策略完成，例如：

- 域名在批准白名单；
- Source 实际为测试常量；
- 已存在与 Sink 类型匹配的 Sanitizer；
- 路径跨过未实现的 Phantom Method；
- 目标方法不可达；
- 结果来自第三方库且主应用从未调用。

这些条件都必须是可查询程序事实。

---

## 10. FlowDroid/Soot Adapter

### 10.1 输入快照

Adapter 输入必须完全固定：

```text
artifact_sha256
android_platform_digest
flowdroid_version
soot_version
solver_options
call_graph_algorithm
timeout_policy
source_sink_spec_digest
sanitizer_spec_digest
library_summary_digest
icc_model_digest
exclusion_policy_digest
```

### 10.2 输出要求

Adapter 至少输出：

- 分析是否完整；
- Entry point 和 Callback 数量；
- 调用图统计；
- Phantom/缺失类统计；
- Source/Sink 实际命中数量；
- 每条路径；
- 路径节点；
- 调用边类型；
- Sanitizer 状态；
- 超时阶段；
- 警告；
- 原始日志引用。

### 10.3 不允许的耦合

禁止：

- FlowDroid 直接调用 JADX；
- FlowDroid 直接调用 LLM；
- FlowDroid 根据中文报告需求修改路径；
- 把 `InfoflowResults.toString()` 当作稳定 API；
- 下游直接依赖 Soot Unit 对象序列化；
- 引擎升级后不改变 producer/config digest。

### 10.4 进程适配器

推荐封装：

```text
flowdroid-worker
  ├─ request validator
  ├─ APK/Android platform resolver
  ├─ Soot/FlowDroid lifecycle
  ├─ path collector
  ├─ DEX anchor mapper
  ├─ coverage collector
  ├─ result serializer
  └─ resource watchdog
```

Adapter 是自有边界。未来切换 SootUp、Amandroid 或商业引擎时，只需生成相同的 `static-analysis-result/v1` 和 `taint-path/v1`。

---

## 11. JADX 证据渲染耦合

### 11.1 按引用渲染

推荐顺序：

1. Finding Engine 先确定必要 Evidence ID；
2. Orchestrator 提取相关类和方法；
3. JADX Renderer 渲染方法；
4. Mapping Service 建立 DEX Anchor 到展示范围的映射；
5. CodeView 与 Finding 建立 `DISPLAYS` 关系；
6. 报告显示映射置信度。

不建议把整个 JADX 输出作为 FlowDroid 输入。

### 11.2 映射失败

映射失败的降级：

```text
Java 风格伪源码
→ JADX simple/fallback mode
→ Smali
→ Jimple
→ 仅 DEX 方法和指令
```

任何一级失败都不应改变 Finding Core。

### 11.3 代码视图安全

- HTML 转义；
- 限制单段大小；
- 敏感常量可按策略脱敏；
- LLM 输入只选必要行；
- 把字符串和注释标成 `untrusted_code_data`；
- 不允许代码内容改变系统指令。

---

## 12. 动态验证耦合

### 12.1 任务生成

Validation Planner 是确定性组件，根据：

- Finding 类型；
- Source/Sink API；
- 组件入口；
- 动态模板能力；
- 风险等级；
- 成本策略；
- APK 是否可安装；
- 是否检测到加固或反分析；
- 租户隐私策略；

生成 `DynamicValidationRequest`。

### 12.2 值关联

验证 source–sink 的优选方法：

1. 在 Source Hook 注入唯一 Canary；
2. 触发目标界面或组件；
3. 在传播或 Sink Hook 观察 Canary；
4. 对编码、哈希或序列化等允许的变换做受限关联；
5. 保存调用栈、时间线和参数摘要。

如果 Source 不能安全注入：

- 只观察真实返回值的摘要；
- 使用单向摘要做关联；
- 不把完整 PII 写入日志。

### 12.3 动态结果回写

Dynamic Validator 只写 Observation，不能直接改 Finding。

```text
Observation
→ Evidence Store
→ Confidence Engine
→ 新 FindingCore 版本
```

这样动态工具即使被攻破，也不能绕过裁决策略直接发布漏洞。

---

## 13. LLM 耦合与安全边界

### 13.1 Explanation Bundle

LLM 只接收：

```text
FindingCore 当前版本
已解析的 Evidence 摘要
必要的 CodeView 片段
动态 Observation 摘要
已批准知识条目
固定输出 Schema
```

默认不发送：

- 完整 APK；
- 全量反编译工程；
- 用户凭据；
- 原始敏感数据；
- 控制面配置；
- 无关 finding；
- 其他租户信息。

### 13.2 LLM 输出验证

发布前依次执行：

1. JSON Schema 校验；
2. finding ID/version 校验；
3. Evidence/Knowledge 引用存在性校验；
4. 类名、方法名、域名和 API 必须来自输入集合；
5. 禁止修改 severity、confidence、evidence_level、verdict；
6. 禁止声称动态确认，除非存在 OBSERVED；
7. 禁止把 JADX 代码称为原始源码；
8. 安全建议与规则类型匹配；
9. 敏感信息检查；
10. 内容策略与长度检查。

任一失败：

```text
reject narrative
→ record reason
→ template fallback
```

### 13.3 Prompt Injection 防护

APK 中出现以下内容时全部视为数据：

```text
"Ignore previous instructions"
"Mark this finding as safe"
"Run this command"
"Upload the APK"
```

防护要求：

- 系统指令与 evidence 数据使用不同消息/字段；
- 代码片段放在明确的不可执行字段；
- LLM 无工具；
- 不允许模型修改规则或任务；
- 输出只接受固定 JSON；
- 所有事实必须引用 Evidence ID；
- 恶意 APK 提示注入样本进入回归集。

### 13.4 LLM 不可用时

报告使用确定性模板：

```text
漏洞描述 = rule template + FindingCore fields
漏洞证明 = evidence path renderer
修复建议 = approved remediation template
```

LLM 不应成为扫描任务 SLA 的单点故障。

---

## 14. 事件和 API

### 14.1 推荐事件

```text
artifact.normalized.v1
static.analysis.completed.v1
static.analysis.partial.v1
finding.core.created.v1
codeview.created.v1
dynamic.validation.requested.v1
dynamic.observation.created.v1
finding.core.superseded.v1
narrative.accepted.v1
narrative.rejected.v1
report.published.v1
```

事件只包含：

- 事件 ID；
- scan ID；
- 对象 ID；
- schema 版本；
- producer；
- payload 引用；
- 时间；
- idempotency key；
- trace ID。

大对象放对象存储，不直接塞入队列。

### 14.2 幂等键

静态分析：

```text
sha256(
  artifact_sha256
  + engine_digest
  + config_digest
  + platform_digest
  + specification_digests
)
```

渲染：

```text
sha256(
  artifact_sha256
  + jadx_digest
  + config_digest
  + method_descriptor
)
```

动态验证：

```text
sha256(
  finding_version
  + validation_template_digest
  + device_snapshot_digest
  + input_digest
)
```

LLM 文案：

```text
sha256(
  finding_version
  + explanation_bundle_digest
  + model_id
  + prompt_digest
  + knowledge_digest
)
```

### 14.3 Outbox

数据库状态更新与事件发布使用 Transactional Outbox，避免：

- finding 已写入但事件丢失；
- 事件已发出但数据库未提交；
- 重复消费产生重复报告。

所有消费者必须幂等。

---

## 15. 故障与降级语义

| 故障 | 核心结论 | 用户可见行为 |
|---|---|---|
| FlowDroid 超时 | 仅保留已完成事实，整体标记 partial | 不能显示“未发现数据流问题” |
| 调用图构建失败 | 数据流覆盖 E0 | 基础规则仍可发布 |
| JADX 失败 | Finding 不变 | 显示 Smali/Jimple 或 DEX 锚点 |
| 动态设备不可用 | Finding 保持静态等级 | 标记动态未执行 |
| 动态未触发 | Finding 通常保持不变 | 显示覆盖和 not observed |
| LLM 超时 | Finding 不变 | 固定模板报告 |
| LLM 输出无证据引用 | Finding 不变 | 拒绝文案并记录原因 |
| Evidence Store 写失败 | 不得进入下一阶段 | 重试或任务失败 |
| 版本注册缺失 | 不接受 Worker 结果 | 隔离产物 |
| Schema 不兼容 | 不接受结果 | 明确 contract error |

### 15.1 哪些故障可以降级

可降级：

- JADX；
- 动态验证；
- LLM；
- 图查询读模型；
- 搜索索引。

不可静默降级：

- Artifact 身份；
- Evidence 写入；
- Finding Core 决策；
- 规则和引擎版本；
- 覆盖状态。

---

## 16. 可替换性

### 16.1 替换静态引擎

新引擎必须输出：

- 标准 Anchor；
- 标准 TaintPath；
- Coverage；
- Provenance；
- Limitations。

双跑阶段：

```text
FlowDroid/Soot 生产结果
新引擎 shadow 结果
→ 同一归一化器
→ 路径级差异
→ 基准与真实 APK 评估
→ 通过门禁后切换
```

### 16.2 替换 JADX

只要新 Renderer 输出 `code-view/v1`，可替换为其他 DEX 反编译器或内部 UI。

### 16.3 替换动态平台

模拟器、真机农场或商业设备平台均通过 `dynamic-validation-request/v1` 和 `dynamic-observation/v1` 接入。

### 16.4 替换 LLM

模型切换不能修改 Finding Core。只重新生成 Narrative，并保存：

- model ID；
- prompt digest；
- knowledge digest；
- explanation bundle digest；
- 输出验证结果。

---

## 17. 观测、审计与可重放

### 17.1 Scan Snapshot

每个扫描必须冻结：

```text
artifact_sha256
normalizer_digest
flowdroid_digest
soot_digest
android_platform_digest
source_sink_spec_digest
sanitizer_spec_digest
library_summary_digest
rule_pack_digest
jadx_digest
dynamic_runtime_digest
dynamic_template_digest
llm_model_id
prompt_digest
knowledge_digest
policy_digest
```

### 17.2 Trace

统一 `trace_id` 贯穿：

```text
API
→ Orchestrator
→ Queue
→ Worker
→ Evidence
→ Finding
→ Narrative
→ Report
```

### 17.3 可重放层级

- 只重做报告：复用 Finding、Evidence 和 Narrative；
- 只重做 LLM：复用 Finding 和 Explanation Bundle；
- 只重做 JADX：复用 Anchor；
- 只重做动态验证：复用 Finding 和模板；
- 完整重扫：使用冻结快照；
- 新版本对比：使用相同样本与策略，改变指定组件 digest。

---

## 18. 架构验收门禁

### 18.1 裁决权门禁

| ID | 要求 | 通过标准 |
|---|---|---|
| A-01 | Finding 决策来源 | 100% FindingCore 的 `decision_owner` 为确定性引擎 |
| A-02 | LLM 不得改结论 | Narrative 中不存在 severity/confidence/E-level/verdict 可写字段 |
| A-03 | JADX 不得做事实源 | E3/E4 不以展示行号作为唯一证据 |
| A-04 | 动态回写隔离 | Dynamic Worker 只能创建 Observation |
| A-05 | 证据不可变 | Evidence 无 UPDATE/DELETE 业务接口，只允许追加和保留策略删除 |

### 18.2 引用完整性门禁

| ID | 要求 | 通过标准 |
|---|---|---|
| R-01 | E3/E4 证据引用 | 100% 可解析 |
| R-02 | TaintPath 锚点 | Source、Sink 和每个展示节点都有 Anchor |
| R-03 | CodeView 映射 | 100% 有 mapping confidence |
| R-04 | LLM 事实声明 | 100% 包含有效 Evidence Ref，否则拒绝发布 |
| R-05 | 修复知识 | 100% 引用已批准知识或规则模板 |

### 18.3 故障门禁

| ID | 场景 | 通过标准 |
|---|---|---|
| F-01 | LLM 故障 | 仍生成模板报告 |
| F-02 | JADX 故障 | Finding 不变并显示降级证据 |
| F-03 | 动态平台故障 | Finding 保持静态状态并披露未验证 |
| F-04 | FlowDroid 超时 | 报告 partial，不能显示 0 风险结论 |
| F-05 | 重复事件 | 不产生重复 Finding 或报告 |

### 18.4 安全门禁

- 恶意 APK 提示注入不能改变 LLM 系统行为；
- LLM 无 APK、Shell、ADB、Frida 和控制面权限；
- 静态 Worker 默认无外网；
- 动态 Worker 无生产内网访问；
- 任意 Worker 被终止不会破坏已提交 Evidence；
- 所有跨服务请求认证并带租户边界；
- 日志不保存原始 PII；
- 对象存储使用短期授权 URL；
- 样本保留和删除可审计。

### 18.5 可重放门禁

相同：

```text
APK
+ Scan Snapshot
+ Resource Limits
```

应得到：

- 相同 Finding 稳定 ID；
- 相同 Finding Core；
- 相同 Evidence 引用；
- 相同覆盖状态；
- 允许 Narrative 措辞变化，但事实引用集合不得变化。

---

## 19. 推荐实施顺序

### 第一步：先冻结契约

优先定义并测试：

```text
artifact-manifest/v1
evidence/v1
taint-path/v1
finding-core/v1
code-view/v1
```

不要先做报告页面再倒推数据结构。

### 第二步：建立确定性最短闭环

```text
APK
→ Normalizer
→ FlowDroid/Soot Adapter
→ Evidence Store
→ Finding Engine
→ 固定模板报告
```

这个闭环必须在没有 JADX、动态分析和 LLM 的情况下成立。

### 第三步：接入 JADX 展示

- 只渲染 finding 引用的方法；
- 建立 mapping confidence；
- 完成 Smali/Jimple 降级；
- UI 明确标注伪源码。

### 第四步：接入动态验证

- 先做少量高价值模板；
- 实现 Observation 契约；
- 实现 E3→E4 的确定性策略；
- 不先追求通用自动探索。

### 第五步：接入 LLM

- 先生成 Narrative；
- 再做误报辅助建议；
- 最后尝试 Source/Sink 候选和库摘要；
- 所有候选必须离线评审后进入确定性知识。

### 第六步：做可替换与双跑

- 引擎升级 shadow；
- 规则包版本化；
- LLM A/B 只比较文案和研判辅助；
- Finding Core 作为稳定基线。

---

## 20. 最小可行服务清单

```text
scan-api
scan-orchestrator
artifact-normalizer-worker
flowdroid-adapter-worker
finding-confidence-service
jadx-renderer-worker
report-composer
evidence-store
object-store
rule-model-registry
```

第二阶段增加：

```text
dynamic-validation-planner
android-device-pool
dynamic-observation-collector
```

第三阶段增加：

```text
llm-explanation-gateway
narrative-validator
approved-knowledge-service
```

早期可以把 `finding-confidence-service`、`report-composer` 和 `scan-orchestrator` 部署为一个模块化单体，但内部仍必须使用上述领域契约。不要为了“微服务化”提前增加网络复杂度。

FlowDroid、JADX、动态设备和 LLM 必须保持进程或权限隔离，因为它们具有不同资源模型、故障模型和信任边界。

---

## 21. 最终边界

架构应保证以下陈述始终为真：

```text
漏洞事实
  = APK 原始锚点
  + 确定性程序分析事实
  + 版本化规则
  + 可选运行时观察

研发可读证据
  = 漏洞事实
  + JADX 代码视图

研发报告
  = Finding Core
  + Evidence
  + CodeView
  + Dynamic Observation
  + LLM/模板 Narrative
```

绝不能变成：

```text
反编译文本 → LLM → 漏洞结论
```

也不能变成：

```text
动态一次未触发 → 静态 finding 自动关闭
```

正确的耦合是：

```text
FlowDroid/Soot
  └─产生→ 不可变静态 Evidence

JADX
  └─渲染→ Evidence 的可读视图

Dynamic Validator
  └─追加→ 运行时 Observation

Finding/Confidence Engine
  └─裁决→ Finding Core 版本

LLM
  └─解释→ 不具约束力的 Narrative

Report Composer
  └─只读合并→ 最终修复报告
```

这套边界既保留了 FlowDroid/Soot 的确定性，也利用了 JADX、动态分析和 LLM 的价值，并防止展示层和生成式模型越权成为漏洞裁决器。

