# EXP-001 Fixture 身份与授权记录

状态：技术授权材料已记录  
日期：2026-07-24  
用途：仅限 `EXP-001` 的本地、单租户静态分析实验

## 授权依据

本次任务请求者明确要求：

> 构建并签名团队自有的正例、负例 APK，记录身份与授权材料，然后执行 EXP-001，获取真实路径和运行证据。

据此，样本负责人角色记录为“当前 Codex 任务请求者”，执行角色记录为“EXP-001 Fixture Builder”。两份 APK 均在当前工作区内从新建源码生成，不包含第三方 APK、第三方应用源码、生产凭据或真实业务接口。

本文件是实验范围内的技术授权记录，不替代企业法务、资产管理或代码所有权系统中的正式证明。将样本移出本实验、交给第三方或用于生产扫描前，仍需按组织流程重新授权。

## 样本身份

| 项目 | 正例 | 负例 |
|---|---|---|
| 包名 | `com.example.exp001.positive` | `com.example.exp001.negative` |
| APK SHA-256 | `e9be0b8beeb600f32e874fcb50a3fd0ff95f3d4e57d93b65fca3ff6bb2783a49` | `b9279ea2d5023b4f8f5dbcf6cfbb29827907bb8d1740c6476c62ed262db4e9ef` |
| `classes.dex` SHA-256 | `83c045ec4e36526452623ac9fb22eabd2ce5ecfb780e96b3d568bbe7b0b1f8c6` | `931dc5919cad04e028b9f2be122b56132533203f716b67487168a41100d09f50` |
| APK 大小 | 16,811 bytes | 16,811 bytes |
| DEX | 单 DEX | 单 DEX |
| 类定义数 | 1 | 1 |
| 已定义方法数 | 5 | 5 |
| DEX method ID 数 | 18 | 18 |

源码仓库：

- 本地 Git commit：`97bfa45094dad39634ec0f0d5cb8481bbdc81170`
- Commit message：`Create authorized EXP-001 positive and negative fixtures`
- Git author：`EXP-001 Fixture Builder <exp001-fixture@invalid>`
- 工作树在导出时无未提交变更。
- [Git bundle](../fixtures/exp001-fixtures.bundle) 保留完整本地提交历史。
- [源码 ZIP](../fixtures/exp001-fixtures-source.zip) 是该 commit 的 `git archive`。

## 签名身份

- 证书主题：`CN=EXP-001 Team-Owned Fixture, OU=Product Security Engineering, O=Local Test Fixtures, L=Shanghai, ST=Shanghai, C=CN`
- 证书 SHA-256：`22d067aafd500ef71b7f22ad0366361319c9a6274cde5a5d210bf1f165cb233a`
- 公钥：RSA 3072 bit
- 有效期：2026-07-24 14:20:31 CST 至 2036-07-21 14:20:31 CST
- APK Signature Scheme：v1、v2、v3 均验证通过
- 用途：非生产 EXP-001 Fixture 签名

交付包只包含[公钥证书](exp001-fixture-certificate.pem)与两份 APK 的签名验证结果。私钥和口令不进入交付包，不能将该测试证书视为生产发布身份。

## 安全边界

- 唯一端点为 `https://collector.invalid/upload`；`.invalid` 是保留域名。
- APK 未在设备或模拟器中执行；本实验只做静态分析。
- 正式 FlowDroid 进程在 macOS `sandbox-exec` 的 `deny network*` 策略下运行。
- 网络拒绝测试在沙箱内返回 `Could not resolve host`，而同一环境在沙箱外已能访问 Maven Central。
- 没有真实业务域名、测试账号、短信、支付或第三方资源消耗。

## 重放与核验

1. 用 Git bundle 恢复源码：

   ```bash
   git clone exp001-fixtures.bundle exp001-fixtures
   git -C exp001-fixtures rev-parse HEAD
   ```

2. 核对 commit 必须为：

   ```text
   97bfa45094dad39634ec0f0d5cb8481bbdc81170
   ```

3. 使用交付包中的 `build/build-fixtures.sh` 重建。该脚本需要 JDK 11、Android SDK Platform 36.1 与 Build Tools 36.1.0。

4. 使用 Android `apksigner verify --verbose --print-certs` 核对签名，并使用 SHA-256 核对 APK 身份。

重建会因重新签名时间、签名块或新建测试密钥而产生不同 APK 哈希；重放分析应使用本交付包中的固定 APK，重建验证则应核对源码行为、包名、DEX 事实和所用签名身份。
