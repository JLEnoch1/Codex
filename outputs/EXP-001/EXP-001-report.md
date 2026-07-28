# EXP-001 实验验收报告

状态：**PASS（固定场景）**  
日期：2026-07-24  
结论范围：授权、单 DEX、未混淆、自有 Fixture 的一个固定设备标识外传场景

## 结论

`EXP-001` 未触发任何既定反证条件：

- 正例三轮均产生 1 条完整 Source–Sink 路径；
- 负例三轮均产生 0 条目标路径和 0 个 E3 Finding；
- 正例 6 个路径节点全部绑定到 `classes.dex` 精确指令；
- Finding Core 三轮相同，稳定 ID 为  
  `finding:cff5811cb8c099f7b03c61b09dab0906c33e8942be2de4ddd5cb38fe798e56eb`；
- 单次运行墙钟时间 0.93–1.16 秒，最大常驻内存 251,609,088–257,900,544 bytes；
- 正式运行默认断网，没有执行 APK，也没有访问真实服务；
- 失败、成功零结果和真实 Finding 已能被适配器区分。

因此：

> FlowDroid/Soot 2.15.1 与 JADX 1.5.5 可以进入“首个固定垂直切片的暂定技术基线”，但仍不能标记为完整产品已采用。

该结论验证了 `ASM-002`、`ASM-003` 和该固定场景内的 `ASM-004`；它不验证真实大型 APK 的准确率，也不满足生产级不可信输入隔离门禁。

## 实验对象

| Fixture | 设计 | APK SHA-256 | 期望 | 三轮实际 |
|---|---|---|---:|---:|
| Positive | `ANDROID_ID → app methods → getBytes → HttpURLConnection OutputStream.write` | `e9be0b8beeb600f32e874fcb50a3fd0ff95f3d4e57d93b65fca3ff6bb2783a49` | 1 E3 | 1 / 1 / 1 |
| Negative | 读取 `ANDROID_ID`，但网络只发送 `"healthcheck"` | `b9279ea2d5023b4f8f5dbcf6cfbb29827907bb8d1740c6476c62ed262db4e9ef` | 0 E3 | 0 / 0 / 0 |

两份 APK 均为 16,811 bytes、单 DEX、1 个类定义、5 个已定义方法，使用相同测试证书签名。源码 commit 与授权材料见[身份与授权记录](identity/identity-and-authorization.md)。

## 分析链与技术选型证据

```mermaid
flowchart LR
    APK["固定已签名 APK"] --> FD["FlowDroid 2.15.1"]
    CFG["Source/Sink + SPARK + StubDroid 摘要"] --> FD
    FD --> XML["原始 XML / 成功零结果日志"]
    XML --> N["确定性归一化"]
    DEX["dexdump 精确指令"] --> N
    N --> E["taint-path + network-binding evidence"]
    E --> F["Finding Core E3"]
    J["JADX / Jimple 可读视图"] -. "仅展示" .-> R["JSON / HTML 报告"]
    F --> R
```

路径不是由 JADX 或 LLM 猜测。FlowDroid/Soot 负责调用图、Jimple IR 与污点传播；`dexdump` 负责回到原始 DEX 指令；确定性规则把完整路径、非允许端点和无 Sanitizer 状态裁决为 E3；JADX 只提供可读视图。

正例路径：

| # | 路径角色 | 方法 | DEX 指令偏移 | 关键语句 |
|---:|---|---|---|---|
| 1 | Source | `readDeviceIdentifier()` | `0x0002be` | `Settings.Secure.getString(...)` |
| 2 | 返回传播 | `readDeviceIdentifier()` | `0x0002c6` | `return-object` |
| 3 | 方法传播 | `onCreate(Bundle)` | `0x000316` | `forwardToNetwork(value)` |
| 4 | 方法传播 | `forwardToNetwork(String)` | `0x0002f0` | `transmit(value)` |
| 5 | 类型转换传播 | `transmit(String)` | `0x000364` | `String.getBytes(Charset)` |
| 6 | Sink | `transmit(String)` | `0x000374` | `OutputStream.write(byte[])` |

网络绑定证据在同一 `transmit` 方法中把 `.invalid` URL、`URL.openConnection`、`HttpURLConnection.getOutputStream` 和最终写入绑定起来；详见[网络绑定证据](normalized/network-binding-evidence.json)。

## 三轮结果与资源

| Run | 结果数 | 墙钟秒 | User CPU 秒 | System CPU 秒 | 最大 RSS bytes | 状态 |
|---|---:|---:|---:|---:|---:|---|
| positive-1 | 1 | 1.12 | 2.34 | 0.15 | 252,461,056 | complete |
| positive-2 | 1 | 1.16 | 2.31 | 0.15 | 254,132,224 | complete |
| positive-3 | 1 | 0.98 | 2.17 | 0.12 | 255,033,344 | complete |
| negative-1 | 0 | 1.01 | 2.32 | 0.13 | 257,179,648 | complete |
| negative-2 | 0 | 0.93 | 2.15 | 0.10 | 257,900,544 | complete |
| negative-3 | 0 | 0.96 | 2.20 | 0.11 | 251,609,088 | complete |

所有运行：

- Java 最大堆：8 GiB；
- FlowDroid 最大线程数：4；
- callback、data-flow、result 阶段超时：各 600 秒；
- 并发：1；
- 网络：`deny network*`；
- 进程退出码：0；
- 日志无 FlowDroid `ERROR`、初始化失败或 OOM。

这里的“4”是分析器线程上限，不是操作系统硬 CPU quota。实际 `CPU / real` 低于 2.4 核，但生产 Worker 仍需独立冻结硬资源隔离。

## 稳定性

- 三轮正例规范化路径 SHA-256 相同。
- 三轮负例规范化空结果 SHA-256 相同。
- 三轮 Finding ID 和 Finding Core 相同。
- Finding Core 规范化语义 SHA-256：`b23a8f4ff9ef4d861217cfb3b089177fdc571b96ce7b749b719ff253a5d1cdc8`。计算输入为 UTF-8、键排序、无非语义空白的 canonical JSON，不是格式化文件本身的字节哈希。
- 原始正例 XML 不是三轮全部字节相同：一轮 `MaxMemoryConsumption` 为 102 MB，另两轮为 100 MB。

这不是路径不稳定。性能遥测已从 Finding Core 身份中移出，同时保留原始 XML 供审计。

## 反证条件验收

| 条件 | 证据 | 结论 |
|---|---|---|
| 正例无完整路径 | 三轮各 1 条，6 节点 | 未触发 |
| 负例产生 E3 | 三轮各 0 条 | 未触发 |
| 关键节点无 DEX Anchor | 6/6 `EXACT_INSTRUCTION` | 未触发 |
| 依赖 JADX 或人工猜测 | Finding Core 不引用 JADX 行号 | 未触发 |
| Finding Core 不稳定 | 三轮同一 ID 与 Core hash | 未触发 |
| 超过 4 线程、8 GiB、10 分钟 | 约 1 秒、约 258 MB、最多 4 线程 | 未触发 |
| 失败被显示为安全 | 校准失败被标为 incomplete；成功零结果需明确完成日志 | 未触发 |
| 无授权或不可重建身份 | 源码 commit、APK/DEX hash、证书、授权记录齐全 | 未触发 |

## 关键产品发现

1. **方法摘要是选型的一部分。** 禁用 taint wrapper 时，正例有 Source 和 Sink 命中，却没有路径；启用随同一已校验发行包提供的 StubDroid 摘要后才恢复 `String.getBytes` 传播。

2. **FlowDroid 进程码不能单独裁决成功。** 初始化失败案例仍返回 0；适配器必须读取错误日志、终止状态和结果工件。

3. **成功零结果没有 XML。** 负例三轮均明确报告 `Found 0 leaks from 0 sources`，但不生成 XML。归一化层必须创建显式空结果，不能把任意“无 XML”当安全。

4. **原始输出不适合直接生成稳定 ID。** 运行时内存字段变化会改变 XML hash；稳定身份应来自排序、去遥测后的语义对象。

5. **Sink 路径与网络归属需要组合证据。** 污点路径证明值到达 `OutputStream.write`；同方法 DEX 事实证明该流来自目标 `HttpURLConnection`。两者缺一不可。

## 场景追踪

| 场景步骤 | 负责组件 | 数据契约/工件 | 验收证据 |
|---|---|---|---|
| 固定 APK 身份 | Artifact Normalizer（实验版） | `experiment-manifest.json` | APK/DEX/证书 SHA-256 |
| Source–Sink 分析 | FlowDroid/Soot | 原始 XML、成功零结果日志 | 六轮 `raw/flowdroid` |
| 路径归一化 | Deterministic Normalizer | `taint-path/v1` | 6 节点和稳定 `tp:` ID |
| 网络绑定 | DEX Evidence Extractor | `network-binding-evidence/v1` | URL 到 OutputStream 的精确指令 |
| E3 裁决 | Deterministic Finding Engine | `finding-core/v1` | 固定 `finding:` ID |
| 可读视图 | JADX/Jimple Renderer | Java-like/Jimple 文件 | 方法级展示，不参与裁决 |
| 模板报告 | Report Renderer | JSON/HTML | 固定描述、证明、修复、验证 |
| 失败/零结果处理 | Engine Adapter | analysis status + explicit empty result | 校准日志与负例三轮 |

## 边界与未完成项

本次通过不代表：

- 大型、混淆、Multi-dex、反射、ICC、Native 或跨端框架 APK 已支持；
- FlowDroid/JADX 已达到完整产品准确率；
- 已验证动态分析、LLM、自动修复、多租户 SaaS；
- `sandbox-exec` 等同于生产级容器或虚拟机隔离；
- 合成 Fixture 的 `medium` 严重性可外推到真实漏洞。

本 Fixture targetSdk 为 35，分析使用已安装且已固定 SHA-256 的 Android 36.1 平台 JAR。进入更广基准前，应补齐平台选择策略和精确 Android 35 对照实验。

## Gate 更新建议

| Gate | 建议状态 | 原因 |
|---|---|---|
| `00_idea_brief.md` | Evidence produced | EXP-001 已产生真实 APK、路径与报告 |
| 产品候选 | 保留 | 核心可行性在一个固定场景成立 |
| FlowDroid/Soot | 暂定基线 | 仅限固定切片 |
| JADX | 暂定展示基线 | 不具裁决权 |
| Product boundary | 仍未冻结 | 需正式接受首个垂直切片与单租户边界 |
| Spec-Kit | 仍未达到 | 尚缺已接受的 Product Brief、PRD/Spec、UX、架构与统一验收矩阵 |
| 实现 | 仍未达到 | 当前是实验适配器，不是生产 Worker |

下一份文档应是 `01_product_brief.md`，前提是正式接受该固定首切片；不应直接生成 Spec-Kit 文件。
