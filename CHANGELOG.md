# mcpkit CHANGELOG

> 本文件由 `matrix-tools/scripts/gen_changelogs.py` 从 git 历史生成，按 tag 切段、取每段内的 conventional commit 渲染。

## [v0.16.8] — 2026-12-30

### 修复(mcp)：列举预算到期先 drain 取消通知再关闭传输

Refs #247
- rawlist.go：sharedIDTransport 登记在飞 notifications/cancelled 发送，覆盖
  Close 先短预算（500ms）drain 再关底层传输——此前异步 best-effort 发送与
  catalogFor 预算到期分支的同步 evict 竞态，stdio server 收不到规范 MUST 的取消通知。
- pool.go：ServerConfig.Timeout godoc 补明同时兼作目录列举（tools/list）预算。
- mcp/issue247_test.go：走 Pool.Tools 全链路的预算超时回归用例（3 轮，旧实现全红）。

### 修复(mcp)：ClassifyError 补 -32042 URLElicitationRequiredError 归 protocol

Refs #248
- errclass.go：ClassifyError 增 URLElicitationRequiredError 分支（errors.Is 值类型匹配，
  锚 mcp-go 官方 AsError 转换路径），与 ClassifyRPCCode(-32042) 的 protocol 判定同口径，
  消除出口 error 链落 KindUnknown 的双入口矛盾。
- conformance/contract.go：新增 CodeURLElicitationRequired(-32042) 常量与 protocol 契约钉子。
- mcp/issue248_test.go：回归用例覆盖无 data 与携带 elicitations 两形态（旧实现 FAIL）。

- 杂务(deps)：依赖地板追到最新——github.com/oekit/pkg v0.94.3

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/pkg` | `v0.94.2` | `v0.94.3` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG **条目**（版本段由发版的 `prewrite` 生成；本仓已有待发版段时，同 PR 会把它重刷到含本次提交——见 PR 正文「待发版段」一节）。
无站点生成物（该仓不需要）

- 杂务(deps)：依赖地板追到最新——github.com/oekit/pkg v0.94.2

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/pkg` | `v0.94.1` | `v0.94.2` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG **条目**（版本段由发版的 `prewrite` 生成；本仓已有待发版段时，同 PR 会把它重刷到含本次提交——见 PR 正文「待发版段」一节）。
无站点生成物（该仓不需要）

- 杂务(deps)：依赖地板追到最新——github.com/oekit/concurrency v0.55.7

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/concurrency` | `v0.55.6` | `v0.55.7` |
| `github.com/oekit/pkg` | `v0.94.0` | `v0.94.1` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG **条目**（版本段由发版的 `prewrite` 生成；本仓已有待发版段时，同 PR 会把它重刷到含本次提交——见 PR 正文「待发版段」一节）。
无站点生成物（该仓不需要）


## [v0.16.7] — 2026-12-30

### 修复(mcp)：池关闭出口统一导出哨兵；panic 收编保 error 身份链

- 新增包级导出哨兵 mcp.ErrPoolClosed（文本保持「mcp: 池已关闭」逐字不变）。
  pool.go / catalog.go 六个池关闭拒绝出口统一返回该哨兵，按包契约用
  errors.Is 可判定终态，不再现造同文本新实例。补测试钉住六个出口及
  Tools / Tool 公共出口的 errors.Is 与同实例语义。
- pool.go 工具装配 panic 收编从 %v pe.Value 改为 %w 包 *async.PanicError：
  error 型 panic 经 PanicError.Unwrap 保留身份链（errors.Is/As 穿透到
  Failed / Tool 出口），文案恢复 PanicError 的 %T 类型段。
- disclose.go 激活器 panic 收编改走 pkg/errors.Recovered + %w 包装：
  激活器 panic(err) 的身份与栈随 *PanicError 保留，等待者拿到的判决 Err
  可 errors.Is/As 判到原始错误。
Refs #242
Refs #243

- 杂务(deps)：依赖地板追到最新——github.com/oekit/concurrency v0.55.6

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/concurrency` | `v0.55.5` | `v0.55.6` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG **条目**（版本段由发版的 `prewrite` 生成；本仓已有待发版段时，同 PR 会把它重刷到含本次提交——见 PR 正文「待发版段」一节）。
无站点生成物（该仓不需要）


## [v0.16.6] — 2026-12-28

### 修复(mcp)：stdio 取消语义补齐——包装器不再冒充 HTTPConnection，取消通知引用 wire ID（#233）

sharedIDTransport 此前自行定义 SetProtocolVersion / RequiresLegacyProtocol 等
能力方法，使 stdio 被 mcp-go 当成 HTTPConnection，client.cancelRequest 恒跳过
notifications/cancelled；raw tools/list 通道直接调 tr.SendRequest 完全绕过取消
钩子；改号后通知 requestId 仍是调用方原始 ID，server 不认。
现改由 wrapSharedID 按 inner 实际能力动态暴露接口（stdio 不再实现
HTTPConnection），非 HTTP 传输在 SendRequest 因 ctx 取消/超时返回时统一补发
notifications/cancelled（引用改号后的 wire ID），并抑制 mcp-go 随后以原始 ID
重发的重复通知；HTTP 传输行为不变（取消由关闭请求流承担）。

### 修复(disclose)：DisclosureGuidance 的 %s 占位对插入值做行归一（#234）

DisclosureGuidance 的 %s 占位此前把插入值原样写进模型面拒绝文案：
远端 server 返回的带换行工具名可在 guidance 里伪造额外指令行（提示注入域）。
现 %s 分支对插入值做行归一（\r\n / \r / \n 折叠为字面 \n，保持单行），
%q 档保持 strconv.Quote 转义不变；DisclosureGuidance godoc 补占位动词说明
（远端可控值须走 %q，%s 仅用于宿主自有可信字符串）。

### 修复(errclass)：新协议保留码经出口 error 链归 protocol（#235）

MCP 2026-07-28 新协议保留码 -32020/-32021/-32022 经
JSONRPCErrorDetails.AsError 产出结构化错误类型
（HeaderMismatchError / MissingRequiredClientCapabilityError /
UnsupportedProtocolVersionError），此前不在 ClassifyError 哨兵清单内
⇒ 出口 error 链全部落 KindUnknown，与 ClassifyRPCCode 对同一 wire
事实的 protocol 判定互相矛盾。现补三个类型判定分支归 KindProtocol，
并在 conformance 契约套件补对应钉子。

- 杂务(deps)：依赖地板追到最新——github.com/oekit/concurrency v0.55.5

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/concurrency` | `v0.55.4` | `v0.55.5` |
| `github.com/oekit/pkg` | `v0.93.2` | `v0.94.0` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG **条目**（版本段由发版的 `prewrite` 生成；本仓已有待发版段时，同 PR 会把它重刷到含本次提交——见 PR 正文「待发版段」一节）。
无站点生成物（该仓不需要）


## [v0.16.5] — 2026-12-28

### 修复(mcp)：Selfchecker.Check 用 isNilClient 拦截 typed-nil client——与 nil 同口径走离线模式（#229）

Check 文档承诺 client 为 nil 时走离线比对模式，但 probe 只判 cli == nil；
typed-nil（接口非 nil、底层 nil 指针）绕过离线分支，随后 cli.Ping（或
Initialize）在 nil 接收者上 panic。补同族判据 isNilClient（reflect 判
typed-nil）并补回归测试（typed-nil 与 nil 同口径判 unreachable）。

- 杂务(deps)：依赖地板追到最新——github.com/oekit/concurrency v0.55.4

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/concurrency` | `v0.55.3` | `v0.55.4` |
| `github.com/oekit/pkg` | `v0.93.1` | `v0.93.2` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG **条目**（版本段由发版的 `prewrite` 生成；本仓已有待发版段时，同 PR 会把它重刷到含本次提交——见 PR 正文「待发版段」一节）。
无站点生成物（该仓不需要）

- 杂务(deps)：依赖地板追到最新——github.com/oekit/pkg v0.93.1

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/pkg` | `v0.93.0` | `v0.93.1` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG **条目**（版本段由发版的 `prewrite` 生成；本仓已有待发版段时，同 PR 会把它重刷到含本次提交——见 PR 正文「待发版段」一节）。
无站点生成物（该仓不需要）


## [v0.16.4] — 2026-12-27

### 修复(mcp)：原始 tools/list 跟随 nextCursor 翻完全部页（#223）

根因：fetchRawToolsList 只发一页 tools/list 且丢弃 nextCursor，分页型
server 的工具面在连接生命周期内静默截断（Pool.Tools/AllowAll 丢工具、
DisclosureGate 把目录内工具误判 terminal_denied、自检误报 ToolMissing）。
修法：
- fetchRawToolsList 循环跟随 nextCursor，每页按当时 cursor 重算 params
  与 StandardHeaders，合并为 {"tools":[…]} raw 结果，逐条 schema 原文无损；
- 重复游标（server 不前进）与超过 1000 页上限即报错 fail-closed，不静默截断；
- typed 回退通道由 mcp-go Client.ListTools 自动翻页，无需改动（注释更新）。
回归：mcp/issue223_test.go TestRawToolsListFollowsNextCursor_Issue223、
TestPagedServerDownstreamRegressions_Issue223、
TestFetchRawToolsListCursorPropagation_Issue223、
TestFetchRawToolsListRejectsRepeatedCursor_Issue223、
TestFetchRawToolsListPageCap_Issue223。

### 修复(mcp)：UnwrapMCPText 提取内嵌资源块 resource.text（#224）

envelopeTextOf 的解析结构只有 Type/Text，循环只认 type=text；type=resource
且 resource.text 携带可读文本的块被「no text payload」占位吞掉（占位文案
还与事实不符）。成功路径 UnwrapMCPText 与错误路径 observationFromPayload
共用本单源，同形态同失。
- mcp/unwrap.go：块结构补 Resource.Text；content 回落顺序为 text 块 →
  resource.text 块 → structuredContent → 占位（text 优先保持既有优先级）
- 回归测试：mcp/issue224_test.go（issue 复现 + image 后 resource + 优先级 +
  无 text/blob 占位/回落 + 错误路径同源）

- 杂务(deps)：依赖地板追到最新——github.com/oekit/concurrency v0.55.3

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/concurrency` | `v0.55.2` | `v0.55.3` |
| `github.com/oekit/pkg` | `v0.92.0` | `v0.93.0` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG **条目**（版本段由发版的 `prewrite` 生成；本仓已有待发版段时，同 PR 会把它重刷到含本次提交——见 PR 正文「待发版段」一节）。
无站点生成物（该仓不需要）

- 杂务(deps)：依赖地板追到最新——github.com/oekit/concurrency v0.55.2

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/concurrency` | `v0.55.1` | `v0.55.2` |
| `github.com/oekit/pkg` | `v0.91.0` | `v0.92.0` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG **条目**（版本段由发版的 `prewrite` 生成；本仓已有待发版段时，同 PR 会把它重刷到含本次提交——见 PR 正文「待发版段」一节）。
无站点生成物（该仓不需要）

- 杂务(deps)：依赖地板追到最新——github.com/oekit/concurrency v0.55.1

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/concurrency` | `v0.55.0` | `v0.55.1` |
| `github.com/oekit/pkg` | `v0.90.0` | `v0.91.0` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG **条目**（版本段由发版的 `prewrite` 生成；本仓已有待发版段时，同 PR 会把它重刷到含本次提交——见 PR 正文「待发版段」一节）。
无站点生成物（该仓不需要）


## [v0.16.3] — 2026-12-26

### 修复(mcp)：非法 JSON 工具入参本地归 KindInvalidArgs（oagentkit/mcpkit#213）

- InvokableRun 入口先校验 args 为合法 JSON，非法即返回 KindInvalidArgs 分类错误且请求不出进程
- 错误文案点明工具 args 入参非法并保留原始解析错误
- 补回归测试覆盖分类、文案与零 CallTool 调用

### 修复(mcp)：Pool 回调移出锁外串行队列，回调内回查池 API 不再自死锁（oagentkit/mcpkit#212）

- 移除 errMu 持锁调用 OnError/OnWarn/OnReap 的实现
- 回调改由 cbMu 保护的队列串行排空：重入/并发触发先入队，由当前 drainer 在当前回调结束后依次执行
- 回调在池锁外运行、可安全回查池 API；补回归测试覆盖回调内回查同池 Tools

### 修复(mcp)：工具级失败结论不入 selfcheck TTL 缓存（oagentkit/mcpkit#211）

- Check 写入缓存前增加 hasToolFailed 判定：存在 ToolFailed 的结论不落缓存
- 一次瞬时工具故障不再污染健康面整个 TTL 窗口，恢复即时可见
- 补回归测试：首次 ToolFailed 后工具恢复，TTL 内复查现算为 ToolOK

### 修复(cmd)：mcp-selfcheck --timeout <=0 回落默认预算（oagentkit/mcpkit#210）

- runSelfcheck 对 <=0 的 --timeout 取 mcp.DefaultSelfcheckTimeout（与库层同口径）
- 外层 ctx 与 SelfcheckOptions.Timeout 使用归一后的预算，避免构造即过期误报 down
- 补回归测试：--timeout 0s/-5s 对健康 server 判 healthy（exit 0）

### 修复(mcp)：会话失效哨兵 ErrSessionTerminated 进入自愈与分类（oagentkit/mcpkit#209）

- isTransportDead 识别 transport.ErrSessionTerminated（streamable HTTP 会话 404 失效）触发重连重试
- ClassifyError 将 ErrSessionTerminated 归 KindUnreachable，消费方拿到可重试面
- 补回归测试覆盖自愈判定、错误分类与自愈重试

### 修复(mcp)：selfcheck 缓存键不可序列化时不共享缓存（oagentkit/mcpkit#208）

- selfcheckCacheKey 在 json.Marshal 失败时返回 cacheable=false，不读也不写 TTL 缓存
- 避免 Expected/ProbeArgs 声明面指纹塌缩成常量导致不同调用方串味并带 Cached=true 背书
- 补回归测试：不可序列化 ProbeArgs/Expected 的调用方各自现算

- 杂务(deps)：依赖地板追到最新——github.com/oekit/pkg v0.90.0

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/pkg` | `v0.89.1` | `v0.90.0` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG **条目**（版本段由发版的 `prewrite` 生成；本仓已有待发版段时，同 PR 会把它重刷到含本次提交——见 PR 正文「待发版段」一节）。
无站点生成物（该仓不需要）

- 杂务(deps)：依赖地板追到最新——github.com/oekit/concurrency v0.55.0

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/concurrency` | `v0.52.0` | `v0.55.0` |
| `github.com/oekit/pkg` | `v0.85.0` | `v0.89.1` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG **条目**（版本段由发版的 `prewrite` 生成；本仓已有待发版段时，同 PR 会把它重刷到含本次提交——见 PR 正文「待发版段」一节）。
无站点生成物（该仓不需要）

- 杂务(deps)：依赖地板追到最新——github.com/oekit/pkg v0.89.0

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/pkg` | `v0.88.1` | `v0.89.0` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG **条目**（版本段由发版的 `prewrite` 生成；本仓已有待发版段时，同 PR 会把它重刷到含本次提交——见 PR 正文「待发版段」一节）。
无站点生成物（该仓不需要）

- 杂务(deps)：依赖地板追到最新——github.com/oekit/concurrency v0.55.0

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/concurrency` | `v0.54.0` | `v0.55.0` |
| `github.com/oekit/pkg` | `v0.87.0` | `v0.88.1` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG **条目**（版本段由发版的 `prewrite` 生成；本仓已有待发版段时，同 PR 会把它重刷到含本次提交——见 PR 正文「待发版段」一节）。
无站点生成物（该仓不需要）

- 杂务(deps)：依赖地板追到最新——github.com/oekit/concurrency v0.54.0

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/concurrency` | `v0.52.0` | `v0.54.0` |
| `github.com/oekit/pkg` | `v0.85.0` | `v0.87.0` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG **条目**（版本段由发版的 `prewrite` 生成；本仓已有待发版段时，同 PR 会把它重刷到含本次提交——见 PR 正文「待发版段」一节）。
无站点生成物（该仓不需要）

- 杂务(deps)：依赖地板追到最新——github.com/oekit/concurrency v0.52.0

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/concurrency` | `v0.51.0` | `v0.52.0` |
| `github.com/oekit/pkg` | `v0.82.0` | `v0.85.0` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG **条目**（版本段由发版的 `prewrite` 生成；本仓已有待发版段时，同 PR 会把它重刷到含本次提交——见 PR 正文「待发版段」一节）。
无站点生成物（该仓不需要）

- 杂务(deps)：依赖地板追到最新——github.com/oekit/pkg v0.85.0

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/pkg` | `v0.84.0` | `v0.85.0` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG **条目**（版本段由发版的 `prewrite` 生成；本仓已有待发版段时，同 PR 会把它重刷到含本次提交——见 PR 正文「待发版段」一节）。
无站点生成物（该仓不需要）


## [v0.16.2] — 2026-12-20

### 新增(mcp)：渐进披露模型面门禁契约——DisclosureGate 三态判定 + Guidance（#64）

根因：渐进披露此前只有 server 面（Catalog：哪些工具**存在**），缺模型面
契约——「工具存在但未披露」（激活后重试必成）与「工具不存在」（该换工具）
需要不同的失败语义；消费方（agent-harness tooldisclose/gate.go）只能把三态
门禁 + 模型面 Guidance 文案手搓在各自仓里，拼法散落必然漂移（其注释自证：
「与其让每个宿主各写一份文案」）。
修法（新契约面 disclose.go，godoc 把三态语义写死）：
- DisclosureState 三态：Allowed 放行 / RetryableDenied 目录内未披露（拒但
  顺手激活，重试必成，模型应原样重试）/ TerminalDenied 目录外（不可重试，
  模型应换工具）——机器可辨，处置层按 State 分流，勿解析文案。
- DisclosureGate：Catalog（server 面）+ loaded（已披露集）+ 可选激活器
  （WithDisclosureActivator：拒时顺手激活，成功即入已披露集，同名下一次
  判定放行——「重试必成」由此兑现；失败上抛 Err，目录事实不变）。
- DisclosureGuidance：库内置模型面文案模板（点名工具/重试或换工具的下一步
  指示），宿主可覆写（WithDisclosureGuidance，零值字段回落内置）。
- 选项命名 XxxOption 纪律；并发安全（激活入集在锁内，并发 Check 恰激活一次）。
与 server 面的分工沿消费仓自述：Catalog=存在面，Gate=可给面。

### 新增(mcp)：Pool 生命周期 API——CloseServer 按 server 断连 + Drain 停机收口（#63）

根因：Pool 此前只有全量 Close 与闲置回收（ReapIdle/StartIdleReaper），缺
Close/Drain 生命周期面——治理热换装（包声明/池/配置热替换）时旧 MCP 连接
无断连路径，只能漏着等闲置回收；回收时机依赖对端空闲行为，不受本方控制，
server 侧连接/租约资源在热治理路径上确定性泄漏（bianque run.go 注释实证：
「旧池不 Close……闲置回收兜底」属无奈对齐，非契约）。
修法：
- CloseServer(name)：按 server 确定性断连（detach+Close 连带目录失效，幂等，
  下次调用透明重建）；与 ReapIdle 分工——池自主决策经 OnError 观测，调用方
  显式发起不发观测噪音；在途调用不等待（自愈层兜底），要等在飞收尾走 Drain。
- Drain(timeout)：停机收口三步语义写死——立即拒新取连（closed 置位，新装配/
  自愈 redial fail-fast）→ 等全部在途调用（leaseUse 登记）归零（上限 timeout，
  超时硬断；<=0 不等待）→ 断全部连接（Close 同构收口：teardown 单源复用）。
- 热替换语义文档化在 Pool godoc：换装旧池时仍持有其工具引用走 Drain，否则
  Close；闲置回收只是兜底，不是热换装的处置契约。
- llm 装饰链同病（issue 提及）不在本仓范围，留待对应仓评估。
测试：断连幂等/目录连带失效/透明重建（真实 HTTP server）+ Drain 三步时序
（门控在飞调用：拒新立即生效、在飞收尾前不返回、收尾后断连）+ 超时硬断 +
幂等交叉。

### 修复(mcp)：PingServer legacy 分支探活补齐目录指纹比对，对齐 modern 口径（#100）

legacy（≤2025-11-25）代际连接的探活此前只 ping 不比对 catalog 指纹：探活
成功即 touch 续命，探活周期 < maxIdle（或未起闲置回收）时连接永不回收、
catalogFor 缓存优先，server 工具面/schema 变化整个连接生命周期不可见——
正是 modern 分支注释里记载、#53 修复过的失败模式，只是没覆盖 legacy 代际。
修法（对齐主流路径，非退役——modern/legacy 按建连协商分流、无切换开关，
legacy 代际仍是受支持的连接类别）：
- legacy 分支 ping 证活后补一发 tools/list，走 refreshCatalogIfChanged
  同口径比对指纹，变化即失效缓存（下次 catalogFor 重列全量转换）；
- 列举失败随探活失败同路径处理：本地取消豁免保留连接，其余摘除、
  下次调用透明重建——与现代分支「列举失败即摘除」语义一致；
- PingServer godoc 声明两代际指纹比对对称不变量（此前不对称未声明）。
测试（先红后绿）：
- TestLegacyProbeRefreshesCatalogOnFingerprintChange：issue 探针复现——
  注入 legacy 连接 + server 增工具 b，三次连续探活首次即失效缓存，
  下次 Tools 重列可见 2 工具；
- TestLegacyProbeListFailureEvicts：锚定 ping 过但列举失败仍摘除连接。
Closes oagentkit/mcpkit#100

### 修复(mcp)：selfHeal 入口单次快照 inner，并发自愈不再误杀健康连接（#99）

InvokableRun 对 inner 双取：:132 调用取 currentInner() 一次、:136 redial 基准
经 currentClient() 重取一次。两取之间跨并发换代窗口（G1 完成 evict→建连→
swapInner C1→C2）时，G2 的 :136 解析到新健康连接 C2 并作为 dead 传入
selfHealRedial——cached == dead 命中 ⇒ 在用健康连接被逐出，G1 重试吃到伪
运输层失败。与 #88 注释自述矛盾：基准必须是「刚在本工具上失败的那条连接」，
双取让基准漂移到下一条。
- InvokableRun 入口 inner := t.currentInner() 单次快照，调用与 dead 基准
  （clientOf(inner)）同源同代；G2 场景变为 dead=C1(快照代) ≠ cached=C2 ⇒
  跳过 evict ⇒ p.client 快路径命中健康连接重试
- currentClient 保留为 currentInner()+clientOf 的组合（语义不变），新增
  clientOf(inner) 参数化解析供快照路径使用
- 修正 redial 字段注释：不固化装配代（#88）也不得 redial 时刻重解析（#99）
- 新增 selfheal_race_test.go：
  - TestSelfHealDeadBasisIsCallGeneration 单元级——G2 停在 C1 代调用里、G1
    完成换代后放行，断言 dead 基准 = 快照代 C1 而非健康 C2（旧实现漂移实证）
  - TestSelfHealConcurrentHealNoHealthyEvict 端到端——真 Pool + 真
    selfHealRedial 闭包 + 建连单飞，G2 门控停在死连接 CallTool 里、G1 整轮
    自愈后放行：断言健康 gen1 关闭数 = 0、dials = 2（旧实现误杀 gen1、
    dials = 3）；反证锚点：真死连接 gen0 仍被正常摘除

### 修复(selfheal)：redial 死连接比对改为 redial 时刻解析当前装配代，两连断后可恢复（#88）

- facaf43

### 修复(disclose)：激活器 panic 转 Err 走 inflight 清理，等待者不再永阻塞（#89）

- c8d37ec

### 修复(errclass)：UnmarshalJSON 空串显式归 KindUnknown，兑现手写配置留空的宽容契约（#90）

- 7b83a86

### 修复(mcp)：DisclosureGuidance 无动词模板原样输出 + 激活器移出门禁锁（#76 #75）

mcpkit#76 宿主自定义文案模板无 %s 动词时 fmt.Sprintf 追加
%!(EXTRA string=…) 伪影直接进模型面拒绝文本（配置期零信号）。
渲染改手工扫描顺序替换：第 1 个 %s/%q 吃工具名、后续吃 server 名
（缺省 Terminal 双占位同约定），%% 折叠字面 %，无动词原样输出，
任何模板形态不再经过 fmt。多占位（此前漏 %!s(MISSING)）一并修复。
mcpkit#75 DisclosureGate.Check 全程持 g.mu 调用宿主激活器：慢激活把
Check/Loaded/Catalog 拖成热路径全局串行段；sync.Mutex 不可重入，
激活器回查门禁（如 reload 读 Loaded() 观测）确定性自死锁。改为单飞
形态：三态判定与 inflight 注册同一临界区（拆两段会让迟到者漏看刚
入集的 loaded 又看不到进行中的激活而重复激活），激活器在锁外执行，
同名并发激活经 done 通道收敛（等激活不等锁）；失败代不留痕迹，下一
次 Check 起新代重试。WithDisclosureActivator 补写锁契约（可回查门禁；
禁对正在激活的同一工具递归 Check）。

### 修复(test)：errcheck——脚本化 helper 的 Fprintf 返回值显式忽略

- 3dae2c5

### 修复(mcp)：探活指纹单源——raw 目录回填 InputSchema，同工具面不再误清缓存（#66）

根因（#53 修复自身引入的回归，v0.11.0 带病发版）：raw 通道目录条目的
tool.InputSchema 恒零值（schema 只存 rawInput），而探活指纹 probeFingerprint
按 json.Marshal(t.InputSchema) 摘要——零值序列化（type:""）与 typed 通道
（PingServer 探活的 ListTools）反序列化的真实 schema（type:"object"+properties）
永不相等。凡走 raw 通道建连的现代协议 server，每次探活成功都误判「工具面
变了」→ refreshCatalogIfChanged 清 catalog → 下次 catalogFor 线上全量重列：
探活周期驱动的 tools/list 风暴，「连接时一次列举」核心不变量被打破，且每轮
重列都是 #65 修掉的 raw/typed 并发窗口。
修法：指纹单源化——parseRawToolsList 以 typed Unmarshal 尽力回填
tool.InputSchema（同一份 wire JSON 双通道各自 Unmarshal 进同一结构，序列化
指纹必相等；失败置零值与类型化通道同败同形）。rawInput 仍保留原文（anyOf
联合声明的无损面不受影响），指纹只锚类型化可见面——探活侧也只见该面，同
口径即相等。「探活」保持不是「重新拉目录」：比对基准仍是会话内已见目录。
回归测试（探针同款）：带属性化 schema 的 server 上，raw 目录与 typed
ListTools 的指纹必相等；同工具面 refreshCatalogIfChanged 不清缓存、工具面
真变（增属性）仍清（#53 原语义保持）。回归态（去掉回填）实测必红。

### 修复(mcp)：request-ID 单源分配——sharedIDTransport 包装共享 transport（#65）

根因：raw 目录通道（fetchRawToolsList）与 mcp-go 类型化 client 写向同一条
transport，但两套互不知晓的计数器（raw 用包级全局 rawReqID、typed 用
per-client，都从 1 起步的稠密小整数）必然重号。stdio transport 按
request.ID 键路由响应：同号在途注册静默覆盖（后写胜）、无匹配应答静默丢弃
——三种后果全落在 agent 循环：typed 调用挂死到 ctx 超时；raw 列举收到串台
的 tools/call 结果解析出 0 条目 + nil error，空目录被写进缓存（grantsAll 场景
该 server 全部工具静默消失）；tools/call 收到串台的 tools/list 结果（LLM 拿到
空信封当工具输出）。
修法：建连单点（dialStdio/dialHTTP）把 transport 包进 sharedIDTransport——
该连接上所有出站请求的 wire ID 都从同一个原子计数器取号（类型化 client 的
per-client 计数器在包装器上被改写不再上 wire），请求侧改号、响应侧还原调用
方原始 ID（SendRequest 同步返回，对调用方无感）。可选能力面全部转发：
BidirectionalInterface（elicitation 带外通道）/HTTPConnection（协商版本头）/
RequiresLegacyProtocol（StreamableHTTP 监听模式的 legacy 判定），包装不改变
client 的协商与带外行为。fetchRawToolsList 的 ID 改占位 0（由包装器改号），
rawReqID 全局计数器退役。
回归测试两层：单元面（32 路并发**同号**调用方 ID → wire ID 互异 + 响应 ID
还原 + 可选接口转发断言，假 transport 把同号在途显式报错）；端到端（脚本化
stdio 子进程延迟应答制造双请求同时在途窗口，raw tools/list 与 typed tools/call
并发 10 轮，结果面双向防串台——回归态实测必红：不包装时首轮即挂死）。

### 修复(mcp)：自愈成功后回写 selfHealTool.inner——此后调用不再先撞死连接（#62）

根因：selfHealTool.InvokableRun 自愈成功后直接返回 fresh.InvokableRun 的
结果，从不替换 t.inner——注释称「redial 换 inner 后 schema 随新工具走」但
实现是空的。此后每次调用都先付一次注定失败的 t.inner.InvokableRun（死连接）
→ 再 redial → 再重试；长会话里同一工具被反复调用时，失败调用与目录装配
按调用次数线性放大。
修法：重试成功后在新增的互斥锁下 t.inner = fresh（重试失败的新工具不回写
——下次调用仍从旧 inner 触发自愈，不进半换装状态）；Info/RawToolName/
OutputSchema 的 inner 读取同入锁（同一工具对象可被多 goroutine 并发调用）。
回归测试断言：首调自愈成功后死工具调用计数与 redial 计数冻结，后续调用
直达新工具。

### 修复(mcp)：catalogFor 竞态收尾——detach 清 tr/protoVersion + -race 回归测试（#61）

根因：catalogFor 对 st.tr/st.protoVersion 的无锁读（v0.10.0 形态：临界区外
读）与 registerConn 的 st.mu 内写构成数据竞争。该读写本身已在 #55（mcpkit#43）
移入临界区快照修复，但两处收尾缺口遗留：
- detachLocked（evict/ReapIdle/Close 三处同构的摘除单源）不清 tr/protoVersion
  ——句柄与连接不同生命周期：evict 后、重新 registerConn 前的窗口里
  catalogFor 会快照到已死 transport（必然失败的列举 + 多一轮 evict 抖动）。
  现随连接一并清空，tr 与 cli 同生共死。
- 缺 -race 回归测试：补 TestCatalogForTransportSnapshotRace——G1 反复装配
  （缓存未命中→快照 tr 走 raw 通道），G2 反复摘连接（触发重 dial→
  registerConn 写同字段），把读移出临界区的回归态在 -race 下必红
  （已实测验证：临时还原 v0.10.0 形态，race detector 立即命中）。

### 重构(selfheal)：删 currentClient 死方法——#99 参数化后无调用方（lint unused 红）

- 964ac68

- 构建：依赖地板对齐——pkg → v0.61.4
- 构建：依赖地板对齐——pkg → v0.61.3
- 构建：解决 go.sum 冲突（rebase 时同 module 两版本取高者）
- 构建：解决 go.mod 地板冲突（rebase 时同 module 两行版本取高者）
- 构建：依赖地板对齐——pkg → v0.61.2
- 构建：依赖地板对齐——pkg v0.60.0 → v0.61.1

- 杂务(deps)：mcp-go 升至 v1.10.0，其余依赖全部追到最新

- mcp-go v1.1.1 → v1.10.0（上游 v2.0.0 是 2026-10-14 的模块迁移提交，两小时后被
  e1bd0abd revert 且远端 tag 已删除，官方最新正式版是 v1.10.0）
- eino v0.9.21 → v0.9.24，indirect 依赖（sonic/gopkg/base64x/jsonparser/easyjson/
  jsonschema-go/jsonschema/v6/logrus/cast/toml/json/arch/exp/sys/text/time/isatty 等）
  全部追到最新
- mcp-go v1.10 的类型化 ToolOutputSchema 已保留 anyOf（v1.1.1 会静默丢失）：
  更新 rawlist 保真对照测试断言与相关注释，raw 通道契约不变
- 验证：gofmt、go vet、go mod tidy -diff、go test -race -count=1 ./... 全绿

- 杂务(deps)：依赖地板追到最新——github.com/oekit/pkg v0.84.0

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/pkg` | `v0.83.0` | `v0.84.0` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG **条目**（版本段由发版的 `prewrite` 生成；本仓已有待发版段时，同 PR 会把它重刷到含本次提交——见 PR 正文「待发版段」一节）。
无站点生成物（该仓不需要）

- 杂务(deps)：依赖地板追到最新——github.com/oekit/concurrency v0.51.0

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/concurrency` | `v0.49.0` | `v0.51.0` |
| `github.com/oekit/pkg` | `v0.79.0` | `v0.83.0` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG **条目**（版本段由发版的 `prewrite` 生成；本仓已有待发版段时，同 PR 会把它重刷到含本次提交——见 PR 正文「待发版段」一节）。
无站点生成物（该仓不需要）

- 杂务(deps)：依赖地板追到最新——github.com/oekit/concurrency v0.51.0

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/concurrency` | `v0.48.0` | `v0.51.0` |
| `github.com/oekit/pkg` | `v0.79.0` | `v0.82.0` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG **条目**（版本段由发版的 `prewrite` 生成；本仓已有待发版段时，同 PR 会把它重刷到含本次提交——见 PR 正文「待发版段」一节）。
无站点生成物（该仓不需要）

- 杂务(deps)：依赖地板追到最新——github.com/oekit/pkg v0.46.0

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/pkg` | `v0.45.0` | `v0.46.0` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG 条目（版本段由下次发版的 `prewrite` 生成）。

- 杂务(modernize)：sort.* → slices.*/min-max 内建——吃 Go 1.21+ 标准库，零行为变化
- 杂务(deps)：依赖地板追到最新——github.com/oekit/concurrency v0.31.2

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/concurrency` | `v0.31.1` | `v0.31.2` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG 条目（版本段由下次发版的 `prewrite` 生成）。

- 杂务(deps)：依赖地板追到最新——github.com/oagentkit/runtime v0.12.5

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oagentkit/runtime` | `v0.12.4` | `v0.12.5` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG 条目（版本段由下次发版的 `prewrite` 生成）。

- 杂务(deps)：依赖地板追到最新——基座 v0.38.0/v0.29.0/v0.8.11 + 矩阵 tier0 新 tag（按本仓依赖取齐）

发版时刻地板时效门禁要求追平。
兼容性实测：go build / go vet / go test -race -count=1 ./... 全绿，go mod tidy -diff 无漂移。

- 杂务(deps)：依赖地板追到最新——github.com/oekit/concurrency v0.28.4

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/concurrency` | `v0.28.3` | `v0.28.4` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG 条目（版本段由下次发版的 `prewrite` 生成）。

- 杂务(build)：补统一 Makefile——本地 ci 门禁与共享 CI 同口径（agentkit#138）
- 杂务(deps)：依赖地板追到最新——github.com/oagentkit/runtime v0.12.0

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oagentkit/runtime` | `v0.11.0` | `v0.12.0` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG 条目（版本段由下次发版的 `prewrite` 生成）。

- 杂务(deps)：依赖地板追到最新——github.com/oagentkit/runtime v0.11.0

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oagentkit/runtime` | `v0.8.0` | `v0.11.0` |
| `github.com/oekit/concurrency` | `v0.25.1` | `v0.27.0` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG 条目（版本段由下次发版的 `prewrite` 生成）。


- 格式：gofmt selfheal_race_test.go——lint 门禁红

## [v0.16.1] — 2026-12-12

- 杂务(deps)：依赖地板追到最新——github.com/oekit/concurrency v0.49.0

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/concurrency` | `v0.48.0` | `v0.49.0` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG 条目（版本段由下次发版的 `prewrite` 生成）。
无站点生成物（该仓不需要）

- 杂务(deps)：依赖地板追到最新——github.com/oekit/concurrency v0.48.0

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/concurrency` | `v0.45.0` | `v0.48.0` |
| `github.com/oekit/pkg` | `v0.76.0` | `v0.79.0` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG 条目（版本段由下次发版的 `prewrite` 生成）。
无站点生成物（该仓不需要）

- 杂务(deps)：依赖地板追到最新——github.com/oekit/concurrency v0.47.0

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/concurrency` | `v0.46.0` | `v0.47.0` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG 条目（版本段由下次发版的 `prewrite` 生成）。
无站点生成物（该仓不需要）


## [v0.16.0] — 2026-12-11

### 修复(mcp)：stdio 工具调用补单请求兜底超时（oagentkit/mcpkit#186）

stdio 传输层此前**零兜底**：挂死的 server（进程活着但不应答）会让 tools/call
永久阻塞——宿主把工具挂进 ReAct 循环时通常给无 deadline 的 ctx ⇒ 调用永不
返回；且在途登记（inFlight）持续挂着 ⇒ 闲置回收（ReapIdle）永远跳过这条连接
⇒ 连接既不被回收也无任何可观测信号。池内「每请求兜底」纪律此前只修了一半
（HTTP 侧有 RequestTimeout）。
- ServerConfig 增 CallTimeout：stdio 工具调用的单请求兜底预算（缺省 10 分钟，
  与 DefaultRequestTimeout 同值）。
- 生效范围**仅 stdio**（Command 非空）：HTTP 侧兜底仍归传输层的 RequestTimeout，
  本层不叠加 ⇒ HTTP 路径行为不变。
- 预算到期 ⇒ 调用返回 deadline exceeded、在途登记释放 ⇒ 连接可被闲置回收。

- 杂务(deps)：依赖地板追到最新——github.com/oekit/concurrency v0.46.0

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/concurrency` | `v0.45.0` | `v0.46.0` |
| `github.com/oekit/pkg` | `v0.76.0` | `v0.78.0` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG 条目（版本段由下次发版的 `prewrite` 生成）。
无站点生成物（该仓不需要）

- 杂务(deps)：依赖地板追到最新——github.com/oekit/concurrency v0.45.0

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/concurrency` | `v0.44.0` | `v0.45.0` |
| `github.com/oekit/pkg` | `v0.73.0` | `v0.76.0` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG 条目（版本段由下次发版的 `prewrite` 生成）。
无站点生成物（该仓不需要）

- 杂务(deps)：依赖地板追到最新——github.com/oekit/concurrency v0.44.1

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/concurrency` | `v0.44.0` | `v0.44.1` |
| `github.com/oekit/pkg` | `v0.73.0` | `v0.75.0` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG 条目（版本段由下次发版的 `prewrite` 生成）。
无站点生成物（该仓不需要）

- 杂务(deps)：依赖地板追到最新——github.com/oekit/concurrency v0.44.0

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/concurrency` | `v0.43.2` | `v0.44.0` |
| `github.com/oekit/pkg` | `v0.71.0` | `v0.73.0` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG 条目（版本段由下次发版的 `prewrite` 生成）。
无站点生成物（该仓不需要）

- 杂务(deps)：依赖地板追到最新——github.com/oekit/pkg v0.71.0

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/pkg` | `v0.70.1` | `v0.71.0` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG 条目（版本段由下次发版的 `prewrite` 生成）。

- 杂务(deps)：依赖地板追到最新——github.com/oekit/concurrency v0.43.2

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/concurrency` | `v0.43.1` | `v0.43.2` |
| `github.com/oekit/pkg` | `v0.70.0` | `v0.70.1` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG 条目（版本段由下次发版的 `prewrite` 生成）。

- 杂务(deps)：依赖地板追到最新——github.com/oekit/concurrency v0.43.1

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/concurrency` | `v0.43.0` | `v0.43.1` |
| `github.com/oekit/pkg` | `v0.69.0` | `v0.70.0` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG 条目（版本段由下次发版的 `prewrite` 生成）。


## [v0.15.1] — 2026-12-05

### 新增(conformance)：MCP 工具面 conformance 契约套件——ErrorKind 五分类与信封契约的合规验证（issue #173）

评审 2.3-问题五「生态兼容性需要形成稳定契约」的机器化形态（方法论对标
oekit/pkg/cache/cachetest：Contract 抽象 + Run 命名子测试矩阵，每子测试钉
一条语义）：
- ErrorKind 五类各自钉典型错误形态（stdlib 传输事实 / JSON-RPC 错误码 /
  isError:true 业务失败），分类锚 wire 事实、不随服务端文案漂移（逆文案
  变体把「字符串匹配判类」的历史反模式钉成判红）；
- KindToolMissing / KindInvalidArgs 不重试口径字面钉住（一万次调用分类
  恒定且 Retryable() 恒 false）；KindUnknown 保守不重试（mcpkit#144
  isError:true 业务失败形态）；
- 元数据信封契约：工具结果出口必带完整 CallToolResult JSON 信封，消费方
  视角断言 content/structuredContent/_meta 不被剥掉；
- iface.RawNamer / iface.OutputSchemer 零值/缺省的消费口径；
- fake transport ×2：CompliantTransport（正对照全绿）+ ViolatingTransport
  （负对照：按文案猜分类 + 剥信封），contract_test.go 钉「违规必判红」；
- 与 guardx/toolfail 分类轴对照表（只对照不互相改判据）写进包文档。
conformance 包只依赖标准库 + testing + iface（零 mcp-go），第三方实现方
可独立 import 做合规验收；判定单源仍留在 mcp/mcp.ClassifyError。

### 新增(api-lifecycle)：接入定级清单（2 包，判据同源 ADR-002）

- api-lifecycle.yaml：mcp/iface 全部 Experimental、since v0.15.0
  （iface 为评审点名的 MCP 协议中立接口面）
- 包注释注入「// 生命周期: Experimental」标记（恰好一处/包；cmd/ 被守卫口径排除不登记）
- 验证：matrix-tools verify_api_lifecycle --repo 红 0；go build/vet 全绿
Refs oagentkit/matrix-tools#256

- 构建：依赖地板对齐——pkg → v0.61.4
- 构建：依赖地板对齐——pkg → v0.61.3
- 构建：依赖地板对齐——pkg → v0.61.2

* build: 解决 go.mod 地板冲突（rebase 时同 module 两行版本取高者）
* build: 解决 go.sum 冲突（rebase 时同 module 两版本取高者）

- 构建：依赖地板对齐——pkg v0.60.0 → v0.61.1

- 杂务(deps)：依赖地板追到最新——github.com/oekit/pkg v0.69.0

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/pkg` | `v0.68.2` | `v0.69.0` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG 条目（版本段由下次发版的 `prewrite` 生成）。

- 杂务(deps)：依赖地板追到最新——github.com/oekit/concurrency v0.43.0

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/concurrency` | `v0.40.0` | `v0.43.0` |
| `github.com/oekit/pkg` | `v0.61.5` | `v0.68.2` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG 条目（版本段由下次发版的 `prewrite` 生成）。

- 杂务(deps)：依赖地板追到最新——github.com/oekit/concurrency v0.42.0

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/concurrency` | `v0.40.0` | `v0.42.0` |
| `github.com/oekit/pkg` | `v0.61.5` | `v0.65.0` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG 条目（版本段由下次发版的 `prewrite` 生成）。

- 杂务(deps)：依赖地板追到最新——github.com/oekit/pkg v0.61.5

chore(deps): 依赖地板追到最新（github.com/oekit/pkg v0.61.5）。


- 文档：依赖清单对齐 go.mod 实际（runtime 依赖边已随 procx 单源解除）

本仓对 runtime 的依赖只有 procx.ChildEnv 一条，切 eekit/pkg/procx 单源后
该依赖边整条消失 ⇒ go.mod 里已无 runtime，**但 README/AGENTS 的
「本仓依赖的矩阵内仓」清单仍列着 runtime**。
清单口径 = go.mod 的**直接**矩阵内依赖（// indirect 不列）⇒ 清单与事实对不上时，
改清单，不改判据（verify_repo_dep_inventory.py）。
连带把正文里已失效的 `runtime.ChildEnv` 改成 `pkg/procx.ChildEnv`。


## [v0.15.0] — 2026-11-23

### 重构：Pool 生命周期 Close(ctx) 契约 + procx 单源切换 + iface 协议中立包

* refactor(mcp): Pool 生命周期面统一 Close(ctx) error 契约
oekit 生态生命周期契约是 Close(ctx) error + 幂等。Pool.Close()/CloseServer(name)/
Drain(timeout) 三处无 ctx/无 error 形态与矩阵协议分裂，宿主收口钩子
（bootstrap AddResource 同型）无法直连。
- Close(ctx) error / CloseServer(ctx, name) error：连接关闭错误经 errors.Join
  聚合返回（前缀 server 名）——「有连接没收干净」从 OnError 隐式信号升级为
  返回值；ctx 为契约参数（Close 是立即路径，文档写明不阻塞任何步骤）。
- Drain(ctx) error：排空窗口由 ctx 编码（WithTimeout）；context.Background()
  保持旧 timeout<=0 不等待语义；窗口期满带在飞硬断返回新哨兵
  ErrDrainIncomplete；连接关闭错误一并聚合。
- teardown 收口改为 namedConn 配对载体，错误聚合需要 server 名指认。
* refactor(mcp): 子进程环境单源切 oekit/pkg/procx，解除对 runtime 的唯一依赖边
procx 双源收敛（P0）落地侧：mcpkit 对 runtime 的依赖只有 procx.ChildEnv 一条
（stdio MCP server 的最小环境白名单），切 pkg 单源后 mcpkit→runtime 依赖边整条
消失——runtime 是 agent 进程运行时仓，MCP 客户端不该为一条环境纪律依赖它。
- 环境 = pkg 基础白名单（净增 TZ/windows 必需组；agent 配置目录键移出——
  MCP server 不是 CLI agent，需要什么由 ServerConfig.Env 显式声明，收紧有据）。
- go.mod runtime require 删除；pkg 转直依赖。
* feat(iface): 协议中立声明面独立成包——toolgate 零 mcp-go 消费的地板前提
「mcp-go 隔离在 mcpkit」在 require 级为真、在模块图级为假：toolgate 只消费
协议中立符号（RawNamer/OutputSchemer/ErrorKind/ClassifiedError），却因 import
mcp/mcp 把 mcp-go 及其闭包拖进自己的模块图（go.mod indirect 实锤）。本包把
协议中立面拆出，地板钉死为纯标准库。
- ErrorKind 全家族（String/MarshalJSON/UnmarshalJSON/Retryable）+ RawNamer +
  OutputSchemer + ClassifiedError 落 iface；mcp/mcp 别名透传（存量消费方不动）。
- 分类判定拆两层：iface.ClassifyStdlibKind（stdlib 可判的传输层事实：
  net/syscall/EOF/PathError/ctx——宿主自产网络错误零 mcp-go 也拿得到分类）；
  mcp.ClassifyError 保留完整判据（JSON-RPC 哨兵/业务 payload/mcp-go 类型化
  断连），stdlib 部分委托 iface。
- 出口包定契约：invokableTool.InvokableRun 与 selfHealTool 两处错误出口经
  Classify 包装（ClassifiedError 保链，errors.Is/As 穿透）——协议层事实在
  出口落定，消费方 iface.KindOf 纯解包即可，不再触协议实现。
- toolgate（下游 PR）切 iface 后 mcp-go 离开其模块图；发版顺序：mcpkit 先发，
  toolgate 抬地板 + go mod tidy 清 indirect。

- 杂务(deps)：依赖地板追到最新——github.com/oekit/pkg v0.59.0

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/pkg` | `v0.58.2` | `v0.59.0` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG 条目（版本段由下次发版的 `prewrite` 生成）。

- 杂务(deps)：依赖地板追到最新——github.com/oekit/pkg v0.58.2

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/pkg` | `v0.58.0` | `v0.58.2` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG 条目（版本段由下次发版的 `prewrite` 生成）。

- 杂务(deps)：依赖地板追到最新——github.com/oekit/pkg v0.58.0

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/pkg` | `v0.57.1` | `v0.58.0` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG 条目（版本段由下次发版的 `prewrite` 生成）。

- 杂务(deps)：依赖地板追到最新——github.com/oekit/pkg v0.57.1

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/pkg` | `v0.56.0` | `v0.57.1` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG 条目（版本段由下次发版的 `prewrite` 生成）。

- 杂务(deps)：依赖地板追到最新——github.com/oekit/concurrency v0.40.0

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/concurrency` | `v0.39.2` | `v0.40.0` |
| `github.com/oekit/pkg` | `v0.55.1` | `v0.56.0` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG 条目（版本段由下次发版的 `prewrite` 生成）。

- 杂务(deps)：依赖地板追到最新——github.com/oekit/concurrency v0.39.2

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/concurrency` | `v0.39.1` | `v0.39.2` |
| `github.com/oekit/pkg` | `v0.55.0` | `v0.55.1` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG 条目（版本段由下次发版的 `prewrite` 生成）。

- 杂务(deps)：依赖地板追到最新——github.com/oekit/concurrency v0.39.1

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/concurrency` | `v0.38.1` | `v0.39.1` |
| `github.com/oekit/pkg` | `v0.52.0` | `v0.55.0` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG 条目（版本段由下次发版的 `prewrite` 生成）。

- 杂务(deps)：依赖地板追到最新——github.com/oekit/concurrency v0.38.1

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/concurrency` | `v0.38.0` | `v0.38.1` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG 条目（版本段由下次发版的 `prewrite` 生成）。

- 杂务(deps)：依赖地板追到最新——github.com/oekit/pkg v0.52.0

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/pkg` | `v0.51.0` | `v0.52.0` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG 条目（版本段由下次发版的 `prewrite` 生成）。

- 杂务(deps)：依赖地板追到最新——github.com/oekit/concurrency v0.38.0

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/concurrency` | `v0.37.0` | `v0.38.0` |
| `github.com/oekit/pkg` | `v0.50.0` | `v0.51.0` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG 条目（版本段由下次发版的 `prewrite` 生成）。

- 杂务(deps)：依赖地板追到最新——github.com/oekit/concurrency v0.37.0

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/concurrency` | `v0.36.1` | `v0.37.0` |
| `github.com/oekit/pkg` | `v0.48.0` | `v0.50.0` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG 条目（版本段由下次发版的 `prewrite` 生成）。


- CI：tag push 也触发门禁（与 oekit 侧同口径）

各仓 CI 薄调用层此前只监听 main push / PR / manual ⇒ 打 tag 不触发 CI：
tag 那一刻没有独立证据（tag 受保护、不可重打，而「tag 后才暴露的错」一个都跑不到）。
本 PR 只加一行：on.push 下加 tags: ['v*']，让 tag 推送也跑共享 workflow
（Lint / Test / CHANGELOG coverage / Receipts / 矩阵登记检查），
与 oekit 侧的薄调用层同口径。
关联：oagentkit/.github 的 tag 面接线。


- 文档(changelog)：预写 v0.15.0 待发版段 + 地板随迁 pkg v0.60.0

* docs(changelog): 预写 v0.15.0 待发版段
由 release.py prewrite 生成。
本提交**只**改 CHANGELOG.md——混入别的文件会被 squash 合成一个提交，
生成器按「实际改了哪些文件」剔除零信息量提交的判据就会失效。
* chore: 依赖地板随迁 oekit/pkg v0.60.0

- 文档(AGENTS)：错误协议宣告对齐实际（stdlib 同型 sentinel；BizError 限 HTTP 宿主，本 org 库层不用）

## [v0.14.0] — 2026-11-14

### 修复(cmd)：stdio 子进程环境走 procx.ChildEnv 白名单、移除单次进程无效的 --ttl(#141,#148)

- 5351804

### 修复(mcp)：initialize 身份改 mcpkit@Version 可注入,ServerConfig.ClientInfo 可覆写

- af61c94

### 修复(mcp)：闲置回收改走 OnReap 专属通道不再污染 OnError 错误面

- adc5c2b

### 修复(mcp)：Aggregate 空输入返回 unknown 不再假绿

- cbcecb6

### 修复(mcp)：catalogFor 落缓存绑定连接代际+registerConn 清残留目录

- 1b54684

### 修复(mcp)：DisclosureGate.Check 加 ctx——激活挂死时等待者/调用方可取消退出

- bc443e7

### 修复(mcp)：isError 业务失败无信号 payload 兜底改 KindUnknown 不重试

- 148ed6c

### 修复(mcp)：探针预算耗尽标 unreachable 不再误报 ToolFailed

- d0d8931

### 修复(mcp)：WithCallMeta 注入即拷贝（快照语义，对齐 llm#68）

- 25eb17a

### 修复(mcp)：入参 schema 解析失败显式上抛——坏 schema 整批不装配，汇入 Failed+OnError（#134）

- 534a857

- 杂务(deps)：依赖地板追到最新——github.com/oekit/concurrency v0.36.0 → v0.36.1
- 杂务(deps)：依赖地板追到最新——github.com/oekit/concurrency v0.36.0

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/concurrency` | `v0.35.1` | `v0.36.0` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG 条目（版本段由下次发版的 `prewrite` 生成）。

- 杂务(deps)：依赖地板追到最新——github.com/oekit/pkg v0.48.0

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/pkg` | `v0.47.1` | `v0.48.0` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG 条目（版本段由下次发版的 `prewrite` 生成）。

- 杂务(deps)：依赖地板追到最新——concurrency v0.35.1 / pkg v0.47.1
- 杂务(deps)：依赖地板追到最新——github.com/oekit/concurrency v0.35.0

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/concurrency` | `v0.34.0` | `v0.35.0` |
| `github.com/oekit/pkg` | `v0.46.0` | `v0.47.1` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG 条目（版本段由下次发版的 `prewrite` 生成）。

- 杂务(deps)：依赖地板追到最新——github.com/oekit/concurrency v0.34.1

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/concurrency` | `v0.34.0` | `v0.34.1` |
| `github.com/oekit/pkg` | `v0.46.0` | `v0.47.0` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG 条目（版本段由下次发版的 `prewrite` 生成）。

- 杂务(deps)：依赖地板追到最新——github.com/oekit/pkg v0.46.0

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/pkg` | `v0.45.0` | `v0.46.0` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG 条目（版本段由下次发版的 `prewrite` 生成）。

- 杂务(deps)：依赖地板追到最新——oekit 基座 wave（concurrency v0.34.0 等）

chore(deps): 依赖地板追到最新——github.com/oekit/concurrency v0.34.0
| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/concurrency` | `v0.33.0` | `v0.34.0` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG 条目（版本段由下次发版的 `prewrite` 生成）。


- 格式(mcp)：gofmt 注释空格规范（本批触及文件的收尾整理）

## [v0.13.2] — 2026-11-12

- 杂务(deps)：依赖地板追到最新——github.com/oagentkit/runtime v0.12.9

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oagentkit/runtime` | `v0.12.8` | `v0.12.9` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG 条目（版本段由下次发版的 `prewrite` 生成）。

- 杂务(modernize)：sort.* → slices.*/min-max 内建——吃 Go 1.21+ 标准库，零行为变化

## [v0.13.1] — 2026-11-11

- 杂务(deps)：依赖地板追到最新——github.com/oagentkit/runtime v0.12.8

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oagentkit/runtime` | `v0.12.7` | `v0.12.8` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG 条目（版本段由下次发版的 `prewrite` 生成）。


## [v0.13.0] — 2026-11-11

### 修复(mcp)：probeFingerprint 改 per-tool 配对指纹（#118）

names 与 schemas 各自独立排序丢失配对关系——两工具 schema 互换时指纹不变，
热更新不可见、缓存继续发旧 schema 绑定。改 name+\\x00+schema 成对拼串后
整体排序（\\x00 不在合法工具名/schema 里，"," join 的构造碰撞一并封死）。

## [v0.12.9] — 2026-11-11

### 修复(mcp)：四组清零——缓存键声明面指纹、探针 payload 信封、错误观察剥壳单源、空名引用哨兵（#109-#114）

* fix(mcp): 四组清零——缓存键声明面指纹、探针 payload 信封、错误观察剥壳单源、空名引用哨兵（#109 #110 #111 #112 #113 #114）
- #109/#113 Selfchecker TTL 缓存键 = server 名 + 声明面指纹（Expected /
  ProbeTools / ProbeArgs / Initialize）——不同声明面的调用方不再拿到第一家
  的派生判定（Tools/Diff/逐工具结论）还带 Cached=true 背书；存入时惰性
  清过期条目，指纹组合不再导致缓存无界增长
- #110/#112 probeTool isError 的 payload 存完整 CallToolResult 信封（json
  .Marshal），与 catalog.go 正常路径同形态——同名 ToolResultError 三种
  payload 形态收口为一种；selfcheck_test 的 payload 构造同步换信封形态
- #111 observationFromPayload 提取收口单源 envelopeTextOf（unwrap.go 同源）：
  逐块找 text、回落 structuredContent、无可提取给占位——首块非文本不再
  产出空壳观察（自纠话术不再信封说谎）
- #114 Pool.Tools「未命中」改独立下标哨兵 missingIdx——spec.Server=="" 的
  未配置引用显式报错，不再静默跳过校验流到 stdio/http 前置校验报错因
测试 4 条回归用例按 issue 号命名；go test -race 全绿。
* style: gofmt（issue_sweep_test.go 结构体字面量对齐）

- 杂务(deps)：依赖地板追到最新——guardx v0.24.2 / textx v0.10.8 / runtime v0.12.7（2026-11-11 列车）
- 杂务(deps)：依赖地板追到最新——github.com/oekit/concurrency v0.33.0

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/concurrency` | `v0.32.0` | `v0.33.0` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG 条目（版本段由下次发版的 `prewrite` 生成）。

- 杂务(deps)：依赖地板追到最新——github.com/oekit/concurrency v0.32.0

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/concurrency` | `v0.31.2` | `v0.32.0` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG 条目（版本段由下次发版的 `prewrite` 生成）。


## [v0.12.8] — 2026-11-10

### 修复(mcp)：PingServer legacy 分支探活补齐目录指纹比对，对齐 modern 口径（#100）

legacy（≤2025-11-25）代际连接的探活此前只 ping 不比对 catalog 指纹：探活
成功即 touch 续命，探活周期 < maxIdle（或未起闲置回收）时连接永不回收、
catalogFor 缓存优先，server 工具面/schema 变化整个连接生命周期不可见——
正是 modern 分支注释里记载、#53 修复过的失败模式，只是没覆盖 legacy 代际。
修法（对齐主流路径，非退役——modern/legacy 按建连协商分流、无切换开关，
legacy 代际仍是受支持的连接类别）：
- legacy 分支 ping 证活后补一发 tools/list，走 refreshCatalogIfChanged
  同口径比对指纹，变化即失效缓存（下次 catalogFor 重列全量转换）；
- 列举失败随探活失败同路径处理：本地取消豁免保留连接，其余摘除、
  下次调用透明重建——与现代分支「列举失败即摘除」语义一致；
- PingServer godoc 声明两代际指纹比对对称不变量（此前不对称未声明）。
测试（先红后绿）：
- TestLegacyProbeRefreshesCatalogOnFingerprintChange：issue 探针复现——
  注入 legacy 连接 + server 增工具 b，三次连续探活首次即失效缓存，
  下次 Tools 重列可见 2 工具；
- TestLegacyProbeListFailureEvicts：锚定 ping 过但列举失败仍摘除连接。
Closes oagentkit/mcpkit#100

- 杂务(deps)：依赖地板追到最新——github.com/oekit/concurrency v0.31.2

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/concurrency` | `v0.31.1` | `v0.31.2` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG 条目（版本段由下次发版的 `prewrite` 生成）。


## [v0.12.7] — 2026-11-10

### 修复(mcp)：selfHeal 入口单次快照 inner，并发自愈不再误杀健康连接（#99）

refactor(selfheal): 删 currentClient 死方法——#99 参数化后无调用方（lint unused 红）

- 杂务(deps)：依赖地板追到最新——github.com/oagentkit/runtime v0.12.6

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oagentkit/runtime` | `v0.12.5` | `v0.12.6` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG 条目（版本段由下次发版的 `prewrite` 生成）。

- 杂务(deps)：依赖地板追到最新——github.com/oekit/concurrency v0.31.1

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/concurrency` | `v0.31.0` | `v0.31.1` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG 条目（版本段由下次发版的 `prewrite` 生成）。


## [v0.12.6] — 2026-11-09

- 杂务(deps)：依赖地板追到最新——github.com/oagentkit/runtime v0.12.5
- 杂务(deps)：依赖地板追到最新——github.com/oagentkit/runtime v0.12.5

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oagentkit/runtime` | `v0.12.4` | `v0.12.5` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG 条目（版本段由下次发版的 `prewrite` 生成）。


## [v0.12.5] — 2026-11-09

### 修复：mcpkit 第三轮 issue 清零（#88 #89 #90）

* fix(errclass): UnmarshalJSON 空串显式归 KindUnknown，兑现手写配置留空的宽容契约（#90）
* fix(disclose): 激活器 panic 转 Err 走 inflight 清理，等待者不再永阻塞（#89）
* fix(selfheal): redial 死连接比对改为 redial 时刻解析当前装配代，两连断后可恢复（#88）

- 杂务(deps)：依赖地板追到最新——github.com/oekit/concurrency v0.31.0

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/concurrency` | `v0.30.1` | `v0.31.0` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG 条目（版本段由下次发版的 `prewrite` 生成）。

- 杂务(deps)：依赖地板追到最新——github.com/oagentkit/runtime v0.12.4

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oagentkit/runtime` | `v0.12.3` | `v0.12.4` |
| `github.com/oekit/concurrency` | `v0.29.0` | `v0.30.1` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG 条目（版本段由下次发版的 `prewrite` 生成）。


## [v0.12.4] — 2026-11-08

- 与 v0.12.3 相比无代码差异（版本号/打包变更）

## [v0.12.3] — 2026-11-08

### 修复(mcp)：DisclosureGuidance 无动词模板原样输出 + 激活器移出门禁锁（#76 #75）

Merge branch 'main' into fix/audit-issues-76-75

- 杂务(deps)：依赖地板追到最新——基座 v0.38.0/v0.29.0/v0.8.11 + 矩阵 tier0 新 tag（按本仓依赖取齐）

发版时刻地板时效门禁要求追平。
兼容性实测：go build / go vet / go test -race -count=1 ./... 全绿，go mod tidy -diff 无漂移。


## [v0.12.2] — 2026-11-08

- 杂务(deps)：依赖地板追平 oekit BOM v0.2.9——pkg v0.37.4 / logx v0.8.10 / concurrency v0.28.4

## [v0.12.1] — 2026-11-08

- 杂务(deps)：依赖地板追到最新——concurrency v0.28.3 / pkg v0.37.3 / runtime v0.12.1 / textx v0.10.1 / guardx v0.23.1（按本仓依赖取齐）

发版时刻地板时效门禁（verify_tag_floor --ref HEAD）要求追平（matrix-tools#188 发版链）。
兼容性实测：go build / go vet / go test -race -count=1 ./... 全绿，go mod tidy -diff 无漂移。

- 杂务(build)：补统一 Makefile——本地 ci 门禁与共享 CI 同口径（agentkit#138）
- 杂务(deps)：依赖地板追到最新——github.com/oagentkit/runtime v0.12.0

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oagentkit/runtime` | `v0.11.0` | `v0.12.0` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG 条目（版本段由下次发版的 `prewrite` 生成）。

- 杂务(deps)：依赖地板追到最新——github.com/oekit/concurrency v0.28.0

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/concurrency` | `v0.27.0` | `v0.28.0` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG 条目（版本段由下次发版的 `prewrite` 生成）。


## [v0.12.0] — 2026-11-07

### 修复(mcp)：六修——竞态收尾/自愈回写/生命周期 API/披露门禁契约/请求 ID 单源/探活指纹单源（#61-#66）

## 概览
六修一 PR：并发数据竞争收尾（#61）、自愈回写（#62）、生命周期 API（#63）、渐进披露模型面契约（#64）、request-ID 单源（#65）、探活指纹单源（#66）。每 issue 一个 commit，根因与修法写在各自 commit body。
close #61
close #62
close #63
close #64
close #65
close #66
---
### #61 catalogFor 无锁读 st.tr/st.protoVersion 数据竞争
**根因**：catalogFor 对 `st.tr`/`st.protoVersion` 的无锁读（v0.10.0 形态：临界区外读）与 registerConn 的 st.mu 内写构成数据竞争。该读写本身已在前轮 #55（mcpkit#43）移入临界区快照修复；本轮收尾两个遗留缺口。
**修法**：① `detachLocked`（evict/ReapIdle/Close 三处同构的摘除单源）清空 `tr`/`protoVersion`——句柄与连接同生命周期，残留旧值会让 evict 后、重注册前的 catalogFor 快照到已死 transport；② 补 `-race` 回归测试 `TestCatalogForTransportSnapshotRace`（G1 反复装配快照 tr、G2 反复摘连接触发 registerConn 写入；已实测验证：临时还原 v0.10.0 无锁读形态，race detector 立即命中，修复态全绿）。
### #62 自愈 redial 后不回写 selfHealTool.inner
**根因**：`selfHealTool.InvokableRun` 自愈成功后直接返回 fresh 的结果、从不替换 `t.inner`——注释宣称「redial 换 inner 后 schema 随新工具走」但实现为空。此后每次调用都先撞一次死连接再 redial，失败调用与目录装配按调用次数线性放大。
**修法**：重试成功后在互斥下回写 `t.inner = fresh`（重试失败不回写，不进半换装状态）；Info/RawToolName/OutputSchema 的 inner 读取同入锁。回归测试断言首调自愈后死工具/redial 计数冻结、后续调用直达新工具。
### #63 Pool 缺 Close/Drain 生命周期 API
**根因**：Pool 只有全量 Close 与闲置回收，无按 server 断连与停机收口——治理热换装时旧 MCP 连接无断连路径，只能漏着等闲置回收（回收时机依赖对端空闲行为，不受本方控制；bianque 注释实证）。
**修法**：新增 `Pool.CloseServer(name)`（按 server 确定性断连：detach+Close 连带目录失效、幂等、下次调用透明重建、在途不等待）与 `Pool.Drain(timeout)`（三步语义写死：拒新取连 → 等在飞收尾（上限 timeout，超时硬断）→ 断全部连接；teardown 与 Close 单源复用）；热替换语义文档化在 Pool godoc（持有旧池工具引用走 Drain，否则 Close）。issue 提及的 llm 装饰链同病不在本仓范围，留待对应仓。
### #64 渐进披露缺模型面门禁契约
**根因**：渐进披露只有 server 面（Catalog：工具存在性），模型面三态语义（存在未披露→激活可重试 / 不存在→终止）与 Guidance 文案只活在 agent-harness 手搓 Gate 里，跨宿主必然漂移。
**修法**：新契约面 `disclose.go`——`DisclosureGate`（Catalog + loaded 集 + 可选激活器）判定三态 `DisclosureState`（Allowed / RetryableDenied / TerminalDenied），拒时顺手激活（成功入已披露集，「重试必成」闭环）、`DisclosureGuidance` 库内置模型面文案可覆写；godoc 把三态语义与「处置层按 State 分流、勿解析文案」写死。选项 `XxxOption` 命名纪律，并发安全。
### #65 raw 通道与类型化 client 的 request-ID 重号
**根因**：raw 目录通道（包级全局计数器）与 mcp-go 类型化 client（per-client 计数器）共用同一条 transport，两套稠密小整数计数器互不知晓、必然重号；stdio 按 ID 键路由响应（同号在途静默覆盖、无匹配静默丢弃）→ 响应串台 + 调用挂死 + 目录被毒成空表。
**修法**：request-ID 单一来源——建连单点（dialStdio/dialHTTP）把 transport 包进 `sharedIDTransport`，该连接上**所有**出站请求（typed 与 raw）的 wire ID 从同一原子计数器取号（请求侧改号、响应侧还原调用方 ID，SendRequest 同步返回对调用方无感）；BidirectionalInterface/HTTPConnection/RequiresLegacyProtocol 可选能力面全转发，协商与带外行为不变；`rawReqID` 全局计数器退役。回归测试两层：单元面（32 路并发同号调用方 ID → wire ID 互异）+ 端到端（脚本化 stdio 子进程延迟应答制造双请求在途窗口，raw tools/list 与 typed tools/call 并发 10 轮双向防串台；回归态实测必红）。
### #66 探活指纹两侧不同源（#53 引入的回归）
**根因**：raw 通道目录条目的 `tool.InputSchema` 恒零值（schema 只存 rawInput），探活指纹按 `json.Marshal(t.InputSchema)` 摘要——零值（`type:""`）与 typed 通道真实 schema（`type:"object"`+properties）永不相等，现代协议 server 每次 PingServer 都误判工具面变了 → 清 catalog → 探活周期驱动的 tools/list 风暴，「连接时一次列举」不变量被打破。
**修法**：指纹单源化——`parseRawToolsList` 以 typed Unmarshal 尽力回填 `tool.InputSchema`（同一份 wire JSON 双通道各自 Unmarshal 进同一结构，指纹必相等；失败与类型化同败同形）；`rawInput` 原文保留（anyOf 无损面不受影响），指纹锚类型化可见面（探活侧同口径）；「探活」不变成「重新拉目录」，基准仍是会话内已见目录。回归测试（探针同款）：跨双通道同工具面指纹必相等 + 同面不清缓存/真变仍清。
---
## 测试
- `gofmt -l .` 空、`go vet ./...`、`go build ./...` 全绿
- `go test -race ./...` 全绿（mcp 包覆盖率 83.6%）
- 数据竞争修复（#61/#65）均带 `-race` 回归测试，且已用「临时还原回归态实测必红」验证测试有牙

- 杂务(deps)：依赖地板追到最新——github.com/oagentkit/runtime v0.11.0

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oagentkit/runtime` | `v0.8.0` | `v0.11.0` |
| `github.com/oekit/concurrency` | `v0.25.1` | `v0.27.0` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG 条目（版本段由下次发版的 `prewrite` 生成）。


## [v0.11.0] — 2026-11-06

### 修复(mcp)：EOF 分类盲区 + 探活刷新目录缓存 + ErrorKind 反解 fail-fast

* fix(mcp): errclass EOF 分类 + 探活刷新目录缓存 + ErrorKind 反解 fail-fast（#52-#54）
mcpkit#52——isUnreachable 认 io.EOF 与 transport.ErrTransportClosed：stdio
server 死亡的经典形态（stdout 裸 EOF）此前落 KindUnknown——不重试不自愈，
最常见故障在分类盲区。
mcpkit#53——现代协议探活的 tools/list 结果不再丢弃：探活成功路径比对目录
指纹（数量+名集+InputSchema 摘要，描述不参与），变化即失效 catalog 缓存
（下次 catalogFor 全量重列）。探活周期 < maxIdle 时 server 工具面/schema
变化此前永久不可见（与 ReapIdle「目录须随失效重列」的自证理由矛盾）。
mcpkit#54——ErrorKind.UnmarshalJSON 未知名串 fail-fast：监控配置 typo
（"unreachble"）此前静默归 KindUnknown（=不可重试）零可见性，与序列化侧
「监控不该看到裸 int」的用心不对称；空串（KindUnknown 的序列化产物）合法
回环。
测试：TestClassifyBareEOFUnreachable / TestErrorKindUnmarshalStrict（含
五 kind 回环）/ TestProbeFingerprintChanges。全仓 -race 绿。
关联 oagentkit/mcpkit#52 oagentkit/mcpkit#53 oagentkit/mcpkit#54
* fix(test): 指纹恒等断言用独立同构切片（staticcheck SA4000）
---------
Co-authored-by: Murphy-Yi <zhangyi@Murphy-YideMac-Mini.local>

### 修复(mcp)：九修——data race/自检缓存语义/传输死亡/Dir/拨号闸/零授予告警/原始名 API

* fix(mcp): 九修——data race/自检缓存语义/传输死亡判定/Dir/拨号闸/零授予告警/原始名 API（#43-#51）
mcpkit#43——catalogFor 的 st.tr/st.protoVersion 读进 st.mu 临界区快照：
与 registerConn 的写入构成 data race（-race 实测：G1 缓存未命中进
catalogFor、G2 自愈 evict+重 dial 写同字段）。
mcpkit#44——Selfchecker 离线模式（cli=nil）改标 unreachable（markAllUnknown
同语义）：不可达 ≠ 工具缺失（依赖故障不得放大成契约故障——自检层自己的
不变量此前被离线路径违反）；且离线结论不入 TTL 缓存。
mcpkit#45——SelfcheckOptions.TTL 语义与文档对齐：<=0 表示不缓存（此前
0 被重映射为默认 30s，巡检按文档传 0 拿到 Cached=true 陈旧结论）；要默认
缓存显式传 DefaultSelfcheckTTL。CLI --ttl 0 同步生效。
mcpkit#48——失败结论永不入缓存（ Reachable=false 一律不落 TTL 缓存）：
一次瞬断被缓存 30s = 恢复不被感知。比失败短 TTL 更强——不可达本来就
不该享受「目录静态」假设。
mcpkit#50——isTransportDead 结构化面优先：mcp-go transport.ErrTransportClosed
走 errors.Is（此前只有文案子串）；文本兜底补 use of closed/connection
reset by peer；doc 声明「非英文/自定义传输的断连不在自愈面」的已知边界。
mcpkit#51——ServerConfig.Dir 直通 stdio 子进程工作目录（cmdFunc 内
cmd.Dir）：sh -c 包装 + 全量转义的注入面与双形态维护负担就此消除；
doc 声明「设 Dir 则不经 shell」。
mcpkit#49——Pool.MaxConcurrentDials 池级装配并发闸（缺省 4）：扇出并发
此前 = server 数，N 个 stdio server 同时拉起 = fork 风暴。
mcpkit#47——Pool.OnWarn 装配期软告警：ToolSpec 空 Allow 且未 AllowAll =
0 工具授予（deny by default 文档化语义），存量配置升级静默「能对话但
无工具可调」——装配期点名 server 与后果（与 OnError 同一串行化纪律）。
mcpkit#46——原始名官方 API：RawNamer 接口（invokableTool 实现）+
RawToolNameOf 帮助函数（无实现回落 Info().Name）；selfheal/observation
两层包装透传（消费方拿到最外层工具断言不断）。按名判定的消费方不再
各自实现剥前缀。
测试：TTL=0 不缓存 / 离线 not-missing-not-cached / 失败不入缓存 /
RawToolNameOf 四态。全仓 -race 绿。
关联 oagentkit/mcpkit#43 oagentkit/mcpkit#44 oagentkit/mcpkit#45 oagentkit/mcpkit#46 oagentkit/mcpkit#47 oagentkit/mcpkit#48 oagentkit/mcpkit#49 oagentkit/mcpkit#50 oagentkit/mcpkit#51
* chore: 删除已无调用方的 markAllMissing（离线模式改标 unreachable 后退役，mcpkit#44）
---------
Co-authored-by: Murphy-Yi <zhangyi@Murphy-YideMac-Mini.local>

- 杂务(deps)：依赖地板追到最新——github.com/oagentkit/runtime v0.8.0

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oagentkit/runtime` | `v0.7.3` | `v0.8.0` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG 条目（版本段由下次发版的 `prewrite` 生成）。
Co-authored-by: Murphy-Yi <zhangyi@Murphy-YideMac-Mini.local>

- 杂务(deps)：依赖地板追到最新——github.com/oekit/concurrency v0.25.1

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/concurrency` | `v0.24.0` | `v0.25.1` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG 条目（版本段由下次发版的 `prewrite` 生成）。
Co-authored-by: Murphy-Yi <zhangyi@Murphy-YideMac-Mini.local>


## [v0.10.0] — 2026-11-05

### 新增(mcp)：Pool.TextResult 装配开关——InvokableRun 可返回剥壳文本（#39）

缺省保持 eino-ext toolHelper 同口径（完整 CallToolResult JSON 信封，宿主
自行剥壳）；Pool.TextResult=true 时 InvokableRun 走本包单源剥壳器
UnwrapMCPText（content[].text 优先、回落 structuredContent、无文本 payload
给紧凑占位）直接返回文本内容——宿主按 tool.Tool 文本惯例直喂 LLM/前端的
多数场景不再需要跨仓维护剥壳配对（bianque files 面板 500 的根因）。
isError 的 ToolResultError 两档同型（payload 恒为信封 JSON），observe 层
契约不受影响。
Co-authored-by: Murphy-Yi <zhangyi@Murphy-YideMac-Mini.local>

- 杂务(deps)：依赖地板追到最新——github.com/oagentkit/runtime v0.7.3

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oagentkit/runtime` | `v0.7.2` | `v0.7.3` |
| `github.com/oekit/concurrency` | `v0.23.3` | `v0.24.0` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG 条目（版本段由下次发版的 `prewrite` 生成）。
Co-authored-by: Murphy-Yi <zhangyi@Murphy-YideMac-Mini.local>


## [v0.9.1] — 2026-11-04

### 重构(mcp)：Tools 扇出收编 fanout.Map、闲置回收收编 loop.Run

Tools 手搓 wg+mutex 扇出改 fanout.Map（项内 panic 旧版被 GoSafe 静默吞掉——
该 server 工具不进 Tools 也不进 Failed，现显式入 Failed 并补发 OnError）；
oauth/取消分类项内打标按失败当时 ctx 判定、汇总侧 errors.As 拆包，ctx 已凉时
未起跑项的裸 ctx 错误同归取消桶。StartIdleReaper 改 loop.Run（单轮 panic
收编循环存活——修复回收协程静默死亡；挂 baseCtx，reapStop 通道退役为
reaping bool）。deps：oekit/concurrency v0.23.3

- 杂务(deps)：依赖地板追到最新——github.com/oekit/concurrency v0.23.2

| 依赖 | 现地板 | 抬到 |
|---|---|---|
| `github.com/oekit/concurrency` | `v0.23.1` | `v0.23.2` |
## 为什么
矩阵的**发版时刻地板时效**门禁（`verify_tag_floor --ref HEAD`）要求：各仓 HEAD
（= 下次发版会发出去的内容）的依赖地板，相对那一刻的依赖最新版本，不能已落后。
oekit 基座与矩阵模块都在高频发版 ⇒ 地板是**跑步机**，落后一格就会判红。
## 兼容性实测
本工具在提交前跑完 `go build` / `go vet` / `go test -race -count=1 ./...`（全绿才提交）
与 `go mod tidy -diff`（无漂移）⇒ 改动**只影响依赖版本**，零行为差异。
只改 `go.mod` / `go.sum` ⇒ 不需要 CHANGELOG 条目（版本段由下次发版的 `prewrite` 生成）。

- 杂务(deps)：依赖地板追到最新——github.com/oekit/concurrency v0.23.1

oekit 基座又发了一版（`concurrency` v0.23.1，2026-10-29 02:19 CST）⇒ 上一轮抬到
v0.23.0 的地板已经落后 ⇒ 再抬一格。
本仓只用到 `concurrency` 的少量 API ⇒ 实测 go build / go vet / go test -race 全绿，
**零行为差异**；go 指令未被顶起。
只改 go.mod / go.sum ⇒ 不需要 CHANGELOG 条目（版本段由下次发版的 `prewrite` 生成）。

- 杂务(deps)：依赖地板追到最新——github.com/oekit/concurrency v0.23.0

oekit 基座发了新版本（pkg v0.31.0 / concurrency v0.23.0 / logx v0.8.0）⇒ 本仓的
依赖地板落后 ⇒ 抬到最新，让**下一次发版**不再带出落后地板（打 tag 时刻的地板
必须是当时的最新——`verify_tag_floor` / `release.py doctor` 都在查这条）。
兼容性实测：本仓只用这些基座包的少量 API ⇒ go build / go vet / go test -race
全绿，**零行为差异**；go 指令未被顶起（本仓的 go 地板不动）。


## [v0.9.0] — 2026-10-28

### 新增(mcp)：按 server + 名字取单个工具，工具归属结构化

issue #30：Pool.Tools 跨 server 返回**扁平列表**，只有 Failed 是按 server 索引的
⇒ 拿到的工具没有「它来自哪个 server」的结构化归属。调用方要取「某个 server 的
某个工具」只能写 `res.Tools[0]` 这种**位置假设**：Allow 给多个工具时取到的
可能是**另一个**工具，server 列举部分失败时同样可能取错——两种失效都是**静默**的
（调用成功、调的是别的工具）。
改动：
- 新增 `Pool.Tool(ctx, server, name)`：按 server + 名字取**单个**工具，
  取不到是**显式错误**（不是静默拿到别的工具）；name 可写原始工具名或
  带 server 的全名（与白名单两种写法一致）；
- `ToolsResult` 增 `ByServer map[string][]tool.BaseTool`：工具归属的结构化面
  ——不让调用方靠位置猜某个工具来自哪个 server；
- `Tools` 的扁平列表保留（既有调用方不受影响），但注释写明它是跨 server 扁平的。
门禁自检：go build ✅ / go vet ✅ / go test -race ✅ 全绿 /
go mod tidy -diff ✅ / gofmt ✅ / golangci-lint 0 issues ✅。
反证样本——取不到时静默降级（不报错）⇒ 1 条红；ByServer 归属面缺失 ⇒ 1 条红。

### 新增(mcp)：工具暴露名带 server 命名空间——模型侧不再有同名歧义

issue #29：装配 eino 工具时工具名直接取 MCP 原始名，**不带 server 命名空间**。
同一个工具名可以来自不同 server ⇒ 给模型的工具清单里就有两组同名工具，模型
无法从名字分辨来源，命中哪个取决于装配顺序（下游实测 4 组同名工具）。
破坏式变更（0.x 阶段 minor 版）：模型侧看到的工具名变成 `server.原始名`。
历史 checkpoint 里的 tool_call 名字与新名对不上。
改动：
- 暴露名 = `server + "." + 原始名`（qualifiedName）；**线上仍是原始名**
  （invokableTool.wireName / callName）；
- 暴露名与线上名**必须分开**（这是本次最容易踩的坑）：此前调用 server 用的就是
  `m.info.Name` ⇒ 只改暴露名会把工具调坏——server 那边登记的是原始名，
  发带命名空间的名字过去它认不出；
- 白名单**两种写法都命中**：原始名（server 内）与全名（`server.tool`）——
  下游配置里两种都常见，跨 server 同名时只有全名是确定的；
- 自愈重装路径（selfHealRedial）两侧都是暴露名 ⇒ 口径一致，不受影响。
兼容性：模型 prompt 里的工具名会变；白名单写法两种都兼容。
门禁自检：go build ✅ / go vet ✅ / go test -race ✅ 全绿 /
go mod tidy -diff ✅ / gofmt ✅ / golangci-lint 0 issues ✅。
反证样本——不加命名空间 3 条红；线上也用暴露名 5 条红；白名单不认全名 1 条红。

### 修复(mcp)：Allow 空列表不再等于全量授予——缺省拒绝，全给必须显式

issue #28：ToolSpec.Allow 为空 = 该 server 的**全部**工具（含破坏性工具），
而这个默认值在配置里**不可见**：一份 `allow: []` 看起来像「没限制」，实际是
把该 server 的全部工具都授予了模型。最小权限的责任整个落到了下游——下游只能
靠事后门禁兜（那时配置已生效、模型已拿到工具）。
破坏式变更（0.x 阶段 minor 版）：
- **空 Allow = 不授予任何工具**（缺省拒绝）；
- 要「全给」必须显式写：AllowAll: true，或 Allow 里含 "*"（两种写法等价，
  同时存在时以 AllowAll 为准）。
改动面：
- ToolSpec 补 AllowAll bool；Allow 的语义注释写明「空 = 拒绝」与迁移写法；
- convTools 的 all 由调用方显式传入（此前是「allow 空 ⇒ all」的隐式推导）；
- assembleTools / selfHealRedial 改收 ToolSpec（白名单与「全给」必须同源，
  否则自愈重装路径会与装配路径判成两回事）；
- 「白名单无一命中 ⇒ Failed」在显式全给时不误报（那台 server 本来就没工具）。
测试迁移（下游同款改动）：依赖旧「空 = 全部」的用例改成显式 AllowAll: true
（elicitation 2 处 / meta 1 处），并把 TestToolsEmptyAllowAll 重写成
TestToolsEmptyAllowGrantsNone + TestToolsAllowAllGrantsAll + TestToolsAllowStillFilters。
兼容性：这是**有意破坏**（缺省拒绝），下游须把「全量授予」改成显式写法
（AllowAll: true 或 allow: ["*"]），改后行为不变。README/AGENTS.md 由生成器
维护，本仓两处未描述该默认值 ⇒ 无文档漂移。
门禁自检：go build ✅ / go vet ✅ / go test -race ✅ 全绿 /
go mod tidy -diff ✅ / gofmt ✅ / golangci-lint 0 issues ✅。
反证样本——空 Allow 回到「全部授予」1 条红；AllowAll 开关不生效 2 条红；
通配符不生效 1 条红。

- 杂务(deps)：oekit/concurrency 依赖地板抬到 v0.22.1

矩阵的**发版时刻地板门禁**（`verify_tag_floor`）要求：打 tag 那一刻的依赖地板
必须是当时的最新。本仓钉在 `oekit/concurrency v0.22.0`，而基座最新已是
`v0.22.1` ⇒ 不抬地板就打不出 tag（tag 受 `protect-tags` 保护**不可重打**）。
改动面：`go.mod` 1 行版本号 + `go.sum` 2 增 2 删。
门禁自检：go build ✅ / go vet ✅ / go test -race ✅ 全绿 /
go mod tidy -diff ✅ / gofmt ✅。

- 杂务(deps)：依赖地板追平上游本轮新版本——github.com/oekit/concurrency@v0.22.0

本仓 HEAD 的依赖地板已落后于各依赖的最新版本（`verify_tag_floor.py --org oagentkit --ref HEAD` 判红）。
本仓一旦发版，就会把落后地板发出去——而 tag 受 protect-tags ruleset 保护、打完不能重打，
只能靠后续版本补齐。
本版只抬依赖地板，不改任何行为：
- github.com/oekit/concurrency v0.22.0 → v0.22.0
对应 issue matrix-tools#143。


- 文档(mcpkit)：刷正 README.md 的层位声明——tier 1 → tier 2

## 现状
本仓 `README.md` 的两处层位声明写的是**层位重定位之前**的旧层位（tier 1），
而矩阵单一数据源 `matrix-tools/modules.json` 说本仓是 **tier 2（集成层）**。
层位重定位的依据见 matrix-tools 提交 `6d800c4`「层位 = 依赖地板」——
tier 2 的定义是「依赖 tier0/tier1 + 重第三方地板」（`modules.json` 的 `tiers` 映射）。
| 位置 | 改前 | 改后 |
|---|---|---|
| `README.md` 第 3 行（定位声明行） | `**tier 1**` | `**tier 2**` |
| `README.md` 第 15 行（`## 定位` 自述行） | `**tier 1**` | `**tier 2**` |
- `modules.json`：`mcpkit` 的 `tier` = **2**，`tiers["2"]` = 集成层
- 本仓 `AGENTS.md` 第 5 行：**已是** `> 矩阵分层：**tier 2**（集成层，依赖 tier0/tier1 + 重第三方地板）`
  ⇒ 改之前，本仓的**两个第一入口互相矛盾**（`AGENTS.md` 说 tier 2、`README.md` 说 tier 1）
## 影响
`README.md` 是仓级的第一入口（人读 + agent 读）。它写 tier 1 而数据源是 tier 2 ⇒
读者按 README 判断依赖方向就会算错，而分层是矩阵的**硬不变量**（tier N 不得依赖 tier > N）。
## 改动
**只改层位数字与层名，其余段落逐字不动**：
- 第 3 行：`**tier 1**` → `**tier 2**`，层名 `（能力层，依赖 tier0）` → `（集成层，依赖 tier0/tier1 + 重第三方地板）`
- `## 定位`：`**tier 1**` → `**tier 2**`，层名 `能力层` → `集成层`
层名与整段括号说明对齐到 tier 2 的权威表述后，与本仓 `AGENTS.md`
及 `llm` / `toolgate` / `tools` / `agent` 四个 tier 2 仓的 README 逐字一致。
diff 只含层位行，`README.md` 的手写段落逐字未动。
## 验收
- [x] `python3 matrix-tools/scripts/verify_repo_tiers.py --root .` ⇒ 本仓 README **红 0**（本地实跑，26 处声明全一致）
- [x] 层位数字与层名与 `modules.json` 一致，且与本仓 `AGENTS.md` 一致
- [x] **纯 .md 改动** ⇒ 不需要 CHANGELOG 条目、不打 tag、不发版（无发版步骤）
关联 oagentkit/matrix-tools#123

- 文档(mcpkit)：刷正 AGENTS.md 层位声明——tier 1 → tier 2

AGENTS.md 的层位声明与矩阵单一数据源 modules.json 不一致。
- 矩阵分层：**tier 1**（能力层，依赖 tier0）→ **tier 2**（集成层，依赖 tier0/tier1 + 重第三方地板）
- 「本仓是 tier 1，只允许依赖 tier ≤ 1 的仓」→ tier 2
modules.json 里 mcpkit 的 tier = 2（层名「集成层」；层位 t1 → t2 时带 eino + mcp-go
地板，MCP 客户端本身绑框架）。层位写错会让人按 tier 1 的口径判依赖方向，
而分层是矩阵的硬不变量。
属 matrix-tools#109 的仓级层位漂移；同批修 queue / obs / skillkit / rag。
diff 只含层位行，AGENTS.md 的手写段落逐字未动。


## [v0.8.6] — 2026-10-23

- 杂务(deps)：oekit 依赖地板抬到 v0.20.2（oekit/pkg 随 concurrency 带到 v0.22.0）

抬 go.mod 的依赖地板，跟到基座（oekit）本轮新版本：
- github.com/oekit/concurrency  v0.19.0 -> v0.20.2
- github.com/oekit/pkg          v0.20.0 -> v0.22.0（indirect，经 concurrency v0.20.2 传递）
本仓自身代码零改动，只改 go.mod / go.sum。
下游要做什么：**go mod tidy**——地板抬高对下游是隐式破坏性变更：
不跑就报 updates to go.mod needed，且报错不提真正原因。
为什么抬：本仓 tip 的地板还钉在 v0.19.0 / v0.20.0，而基座那边 concurrency
最新已是 v0.20.2、pkg 最新已是 v0.22.0。矩阵的「发版时刻地板时效」门禁
（verify_tag_floor.py --org oagentkit，默认 HEAD 口径）报红：下一次打 tag
就会把落后地板发出去，而 tag 受 protect-tags 保护不可重打。
为什么无行为差异：上游 concurrency v0.19.0 -> v0.20.2 只动了 syncx/（新增
Gate.TryAcquire；KeyedGate 的 release 幂等标记由裸 bool 改 atomic CAS）
与文档/CI 文件，async/ 与 singleflight/ 一字未动——而这两个正是本仓唯一
import 的子包。oekit/pkg v0.20.0 -> v0.22.0 是纯增量（pathx 新增
filename/glob/safename、stringx 新增 csv），且本仓未直接 import oekit/pkg
的任何子包。
门禁：go build / vet / test -race 通过，gofmt -l 空，go mod tidy -diff 空。

- 杂务(ci)：试点开启 issue 回执门禁——本仓自己 issue 的回执由本仓负责

issue matrix-tools#90 的第 ③ 步（单仓试点）。共享工作流（oagentkit/.github）新增了
`Receipts (issue 回执落地)` job，但**默认是关的**（老调用层零行为变化）——
本 PR 显式开启，做一次单仓试点。
范围口径 `repo` = 非 PR 事件只判调用方本仓；**PR 事件恒判 PR 的 base 仓**（= 本仓），
与 scope 无关。跨仓全量审计的**唯一硬失败归属地**是 matrix-tools 的每日定时 job
（06:17），本仓不开全矩阵 ⇒ 别的仓的缺口不会把本仓的 PR 弄红。
回退方式：删掉本 PR 加的那两行即可（共享工作流里该开关的默认仍是关的）。
Refs: oagentkit/matrix-tools#90


## [v0.8.5] — 2026-10-21

- 杂务(deps)：依赖地板跟到矩阵本轮新版本——runtime v0.7.2

## 下游要做什么
**`go mod tidy`**。地板抬高对下游是**隐式破坏性变更**：不跑就报
`updates to go.mod needed`，且报错不提真正原因（**不是本仓的 API 变了**）。
本仓**自身代码零改动**——只看本仓的 diff 看不出这是一次地板抬高。
## 为什么抬
上一版 tag 打出去时，它依赖的模块的**新版已经先发出**了——
即「打 tag 那一刻地板就落后」。矩阵的「发版时刻地板时效」门禁
（`verify_tag_floor.py --org oagentkit --latest-only`）当场报红：
- github.com/oagentkit/runtime@v0.7.2
门禁给的修法是「抬 go.mod 地板 → go mod tidy → 重新发 tag」。
本 PR 就是那条修法。
## 为什么无行为差异
被抬的这几个版本**自身也都是纯依赖地板追平**（各仓代码零改动，只抬
`oekit/pkg` / `oekit/concurrency` / `guardx` / `llm` 四类地板之一），
本仓用到的转发面与符号集一字未动。
## 门禁
```
go build / vet / test -race   ✅
gofmt -l .                    ✅ 空
```


## [v0.8.4] — 2026-10-21

- 杂务(deps)：依赖地板追平上游本轮新版本——oekit/concurrency v0.19.0 oekit/pkg v0.20.0

## 下游要做什么
**`go mod tidy`**。地板抬高对下游是隐式 breaking：不跑就报
`updates to go.mod needed`，且报错不提真正原因（**不是本仓的 API 变了**）。
本仓**自身代码零改动**——只看本仓的 diff 看不出这是一次地板抬高。
## 抬了哪几块、为什么无行为差异
**`github.com/oekit/concurrency` v0.18.0 → v0.19.0**
上游 diff 只动了 2 个包：
- `retry`：**抖动 panic 修复**——`rand.Int63n` 的契约是 n > 0，而「退避幅度为 0」
  是生产可达路径（cfg.Delay=0 / DelayHint 返回 0 / float64→int64 溢出成负数），
  旧实现在这些路径上直接 panic。改为钳到 [0, MaxInt64]。
- `syncx`：新增全局在飞闸门原语（`Gate`）+ 说明同步。
**`breaker` 与 `async` 两个包一字未动。**
**本仓实际 import 的 `oekit/concurrency` 子包：async singleflight **
与上游改动相交的：**（无）**
**`github.com/oekit/pkg` v0.18.0 → v0.20.0**
上游 diff 只动了 5 个包：
- `errors`：**纯增量**——新增 `Errorf`（格式化 + `%w` 包装，nil-safe）。
  `New`/`As`/`Is`/`Unwrap`/`Wrap` 是同型透传，一字未动。
- `httpjson`：**退避溢出修复**——旧写法 `base << (attempt-1)` 在 attempt 较大时
  int64 溢出成负数，负数绕过 `MaxDelay` 封顶，`time.After(负数)` 立刻返回
  ⇒ **该轮退避彻底消失**。改为乘法 + 饱和封顶。正常 attempt 数（1..20）下
  结果**逐字相同**，差别只在溢出的病态路径。
- `urlguard`：**纯增量**——新增 `WithExactHosts`，未设置时行为与既有完全一致。
- `stringx`：**仅注释**（补 `TruncEllipsis` 的 n 语义说明）。
- `pathx`：新增包（`SanitizeRel` 等）。
**本仓实际 import 的 `oekit/pkg` 子包：（本仓未直接 import oekit/pkg 的任何子包）**
与上游改动相交的：**（无）**
## 门禁
```
go build / vet / test -race   ✅
gofmt -l .                    ✅ 空
```


- 文档(AGENTS)：补「发版顺序」小节，指向 org CONTRIBUTING 单一副本

13 个业务仓的 AGENTS.md 此前对发版顺序零覆盖（只有 textx 有个
「### 版本与发版」标题，但里面只讲 SemVer 与 module 路径），
发版顺序只写在 org 规则仓的 .github/CONTRIBUTING.md 里，单仓读者看不到。
本次只加**指针 + 本仓相关提醒**，runbook 本体保持**单一副本**
（CONTRIBUTING §发版），避免 13 份副本各自漂移。
覆盖四条：
- CHANGELOG.md 由 matrix-tools/scripts/gen_changelogs.py 从 git 历史生成，不要手改
- tag 必须落在 CHANGELOG 提交之后（下游 go get 拿到的是 tag 快照）
- 警告：无参重生成会吞掉待发版段，--next-version 是唯一能产出待发版段的开关
- 本仓相关提醒（见正文）


## [v0.8.3] — 2026-10-20

- 杂务(deps)：依赖地板抬到最新

地板对齐到发版时刻的各依赖最新 tag：
- oekit/pkg、oekit/concurrency 抬到 v0.18.0（oekit/logx 已是最新 v0.7.1）
- 矩阵内跨仓依赖抬到各仓最新 tag
依据 matrix-tools#44：最新 tag 的依赖地板在「打 tag 那一刻」就已落后一格，
只能靠后续版本补齐（tag 受 protect-tags ruleset 保护不能重打）。


## [v0.8.2] — 2026-10-20

### 新增(mcp)：自检 / 工具目录差集 / 健康聚合 / 错误分类原语

补一组**通用 MCP 客户端能力**——此前这四件事在下游各写一遍
（自研 server 自检命令、自研 /health 深检聚合、自研工具面缺失比对，
另一个下游项目还写了形态不同的第四遍）。它们与「运维诊断」这个领域无关，
是任何 MCP 客户端都可能需要的原语。
## 新增 API
### 错误分类（mcp/errclass.go）
```go
type ErrorKind int
const (
    KindUnknown ErrorKind = iota
    KindUnreachable   // 连不上 —— 基础设施问题：重试/换节点/报警
    KindProtocol      // 协议错 —— server 实现不合规：修 server/升级
    KindToolMissing   // 工具不存在 —— 配置或契约问题：改配置/改契约，不要重试
    KindInvalidArgs   // 参数错 —— 调用问题：改调用方，不要重试
)
func ClassifyError(err error) ErrorKind
func Classify(err error) error   // 包装但保留 errors.Is/As 链
func KindOf(err error) ErrorKind
```
判据锚在**协议层事实**上，不做字符串匹配：JSON-RPC 走 mcp-go 官方哨兵
（`mcp.ErrInvalidParams` / `mcp.ErrMethodNotFound` / `mcp.ErrInternalError` …），
网络层走 `net.Error` / `syscall.ECONNREFUSED` 等错误链类型。
下游此前各自 `strings.Contains(err.Error(), "connection refused")` 判类型，
文案一改就失效。
**关键区分**：工具不存在（契约问题）与参数错（调用问题）处置完全不同——
前者重试一万次那个工具也不会出现，后者重试不会让非法参数变合法。
两者 `Retryable()` 均为 false。
### 工具目录差集（mcp/catalog_diff.go）
```go
type Catalog struct { Server string; Tools []string }
func NewCatalog(server string, tools []string) Catalog
func (c Catalog) Contains(name string) bool
type CatalogDiff struct {
    Missing []string  // 声明了但实际没有（expected - actual）
    Extra   []string  // 实际有但没声明（actual - expected）
}
func Diff(expected, actual Catalog) CatalogDiff
func DiffNames(expected, actual []string) CatalogDiff
```
**双向**是刻意的：只看一个方向会漏掉一半的治理问题——
只看 Missing 漏掉「没声明却存在」的工具（授权面之外的开洞），
只看 Extra 漏掉「声明了却没有」的工具（装包≠开洞）。
结果是「装包≠开洞」「授权面 ⊄ 契约面」这类规则的数据基础。
### 自检（mcp/selfcheck.go）
```go
type SelfcheckOptions struct {
    Server     string
    Timeout    time.Duration
    TTL        time.Duration        // 目录缓存 TTL（0=不缓存）
    ProbeTools bool                 // 逐工具实调探测（有副作用）
    ProbeArgs  map[string]any
    Initialize bool                 // 自检前先发 initialize 握手
    Expected   Catalog              // 声明期望的工具面
}
type SelfcheckResult struct {
    Server    string
    Reachable bool
    Tools     []ToolCheck           // 每工具一条：可用/失败/原因
    Catalog   Catalog
    Expected  Catalog
    Diff      CatalogDiff
    Kind      ErrorKind
    Err       error
    Cached    bool
    At        time.Time
}
type Selfchecker struct{ /* ... */ }
func NewSelfchecker() *Selfchecker
func (s *Selfchecker) Check(ctx, cli client.MCPClient, opts SelfcheckOptions) SelfcheckResult
```
TTL 缓存的理由：MCP 侧工具目录在连接生命周期内视为静态（见 catalog.go），
没有 TTL 时每次巡检都会打一轮 tools/list——部署机的巡检会把 server 压垮。
**连通性判据是「列举成功」而非「ping 成功」**：ping 并非所有 server 都支持
（实测未 Initialize 的 client 直接回 "client not initialized"，而它活得好好的）。
只认 ping 会把「server 活着但没实现/没初始化 ping」误判成 down。
### 健康聚合（mcp/health.go）
```go
type HealthState string
const (
    HealthHealthy  HealthState = "healthy"
    HealthDegraded HealthState = "degraded"
    HealthDown     HealthState = "down"
)
type Health struct {
    State HealthState
    Servers []string
    Issues []HealthIssue   // 逐条：server / tool / 分类 / 原因
    Total, HealthyCount, DegradedCount, DownCount int
}
type HealthIssue struct { Server, Tool string; Kind ErrorKind; Reason string }
func Aggregate(results []SelfcheckResult) Health
```
## 三态判定依据（写死，不留给调用方猜）
- **down** —— 有 server 连不上（基础设施故障：进程挂了/网络不通）。
- **degraded** —— 全部 server 连得上，但至少一个能力不可用
  （工具缺失 / 个别工具调用失败）。
- **healthy** —— 全连得上，且声明的工具全在且可调。
**关键歧义：「工具缺失」归 degraded，不是 down。** 这是下游踩过的坑——
把工具缺失当 server 挂了，依赖故障被放大成平台故障。理由是处置完全不同：
server 连不上 ⇒ 该 server 能力**全部**不可用；工具缺失 ⇒ server **活着**且
在正常服务，只是没有某个工具。若把工具缺失算 down，一个 server 少个工具
平台就被判全挂 → 告警风暴 + 流量全量切走，而它其实还能服务其他工具。
**连带语义**：server 挂掉时，它的工具状态标 `unreachable`（未知）而非
`missing`（确认没有）——没应答时无从知道有没有那个工具。
聚合时 unreachable 的工具**不计入** missing 计数，否则「server 挂了」
会被算成「N 个工具缺失」，再次把基础设施故障伪装成契约故障。
**判据可观察**：Issues 逐条给出 server / tool / 分类 / 原因——
能看出是哪个 server 的哪个工具出的问题，不是只给一个总体布尔。
## CLI 入口
`cmd/mcp-selfcheck`：
    mcp-selfcheck selfcheck --url http://127.0.0.1:8931/mcp --server fs \
        --expect read --expect write --json
退出码：0=healthy、1=degraded、2=down、3=用法/连接错误。
## 测试
全部用**假 server**（编排型 client 假体 + in-process MCP server），不连网、
不依赖真实 MCP 服务端。覆盖：错误分类 4 类（且工具不存在与参数错可区分、
重试语义不同、错误链不丢）、Diff 双向差集与有序性、Selfcheck 结构化结果、
TTL 命中/过期、探针发现「工具在但调不通」、三态聚合、
**「工具缺失 ≠ server 挂」的具体用例**、「server 挂了不被算成 N 个工具缺失」。
## 零依赖
未引入任何新依赖——只用本仓已有的 mcp-go / eino。
* docs(changelog): 预写 v0.8.2 待发版段（自检/健康/错误分类原语）
打 tag 前必须先有自己那一段——tag 快照里缺自己版本的发布说明 = 发布说明残缺（见 verify_changelog_at_tag.py 与 matrix-tools#17）。

## [v0.8.1] — 2026-10-20

### 修复(docs)：Allow 是字段不是方法——改指 Pool.Tools 与 ToolSpec.Allow

Co-authored-by: Claude Opus 4.8 (1M context) <noreply@anthropic.com>

## [v0.8.0] — 2026-10-19

- 杂务(deps)：依赖地板对齐远端最新（runtime v0.7.0） (13)

matrix-tools 的 verify_dep_floors.py 首次全矩阵扫描查出的地板漂移，本仓是受影响仓之一。
本轮按 tier 拓扑顺序推进：tier0（textx / runtime / guardx / queue）先发，
本仓再把地板跟到它们的新 tag——否则就是「发了新的、旧的立刻变落后」，永远收敛不了。
所升版本与原钉版本相比源码零改动，逐版实测确认：
- textx v0.4.0→v0.5.0 / runtime v0.6.0→v0.7.0 / guardx v0.4.1→v0.5.0
  全树逐字节相同（diff -rq 退出码 0）
- oekit/pkg v0.14.0→v0.15.1  仅新增 urlguard 包（纯标准库，pkg 的 go.mod
  连 require 块都没有，零新增三方依赖）
- oekit/concurrency v0.17.0→v0.17.1  仅三个文档文件
- oekit/logx v0.7.0→v0.7.1  仅 CI 配置与文档
无 API 变更、无兼容风险。
本地门禁：go mod tidy -diff 无输出 / go build / go vet / gofmt / go test -race 全通过。
关联 oagentkit/matrix-tools#13


## [v0.7.0] — 2026-10-19

- 杂务(deps)：依赖地板对齐远端最新（runtime v0.6.0 / concurrency v0.17.1）

matrix-tools 的 verify_dep_floors.py 首次全矩阵扫描查出：43 条第一方依赖里
28 条落后，横跨 11 个仓；本仓是其中之一。
所升版本与本仓原钉版本相比源码零改动，逐版实测确认：
- textx v0.3.0→v0.4.0 / obs v0.4.1→v0.5.0 / runtime v0.5.0→v0.6.0 /
  mcpkit v0.5.1→v0.6.0  全树逐字节相同（diff -rq 退出码 0）
- oekit/pkg v0.14.0→v0.15.1  仅新增 urlguard 包（纯标准库，pkg 的 go.mod
  连 require 块都没有，零新增三方依赖）
- oekit/concurrency v0.17.0→v0.17.1  仅三个文档文件
- oekit/logx v0.7.0→v0.7.1  仅 CI 配置与文档
无 API 变更、无兼容风险。
本地门禁：go mod tidy -diff 无输出 / go build / go vet / gofmt / go test -race 全通过。


## [v0.6.0] — 2026-10-19

- 杂务(deps)：oekit 依赖升级（concurrency v0.16.0→v0.17.0）

本 PR 含两项改动。
## 1. oekit 依赖地板
姊妹矩阵 oekit 的 `concurrency` 出了 v0.17.0，依赖地板一并对齐。
升级前已核对 `oekit/concurrency` v0.16.0...v0.17.0 的全部 2 个提交：
- `feat(ratelimit): KeyedLimiter.Create 护栏内原子登记 (Fixes #33)` — `ratelimit/keyed.go` +28 行
- `docs: 矩阵总览表 DESC 口径同步` — 仅 AGENTS.md / README.md / CHANGELOG.md
无 breaking / remove 标记，未触及任何已有导出签名，故为纯补丁式升级。
## 2. 迁出被 force 移动过的 tag
本仓原先依赖的姊妹仓 tag（发布后被强推到了重写后的 main）内容已与
sum.golang.org 记录不一致，于是任何走 `proxy.golang.org` 或 `GOPROXY=direct`
的构建都会 SECURITY ERROR。本地往往不报错——模块缓存预热 + goproxy.cn
还留着移动前的字节，把问题掩盖了。
已为 8 个模块重打不可变的**附注 tag**（内容与被移动 tag 指向同一 commit，
只换版本号，让校验和数据库重新记录一次正确哈希），并把依赖迁过去。
`go.sum` 的 h1 全部取自 sum.golang.org，仅就地替换目标模块的两行
（zip h1 + go.mod h1），其余行不动。


## [v0.5.1] — 2026-10-18

- 与 v0.5.0 相比无代码差异（版本号/打包变更）

## [v0.5.0] — 2026-10-18

### 新增：mcpkit 仓建立——MCP 工具池（1 包）

从 agentkit 单仓切出 tier1 能力层模块，module 路径 github.com/oagentkit/mcpkit。
收编 mcp 包：MCP 客户端/工具池、工具目录、建连单飞、自愈与租约管理、UnwrapMCPText。
矩阵内依赖：runtime（procx）。外部地板 mcp-go + eino + eino-contrib/jsonschema。
AGENTS.md 立了三条纪律：建连必须单飞、等待方 ctx 各自生效、工具注解 nil 视为规范缺省。
门禁：go build / go vet / go test -race 全绿，gofmt 干净。

- 杂务(deps)：依赖地板升到「历史最新 + 0.1.0」

本轮做了版本线重置：清空全部历史 tag，按「历史最新 + 0.1.0」重打新版本
（如 llm v0.6.0 → v0.7.0、toolgate v0.6.1 → v0.7.0、agentkit v1.3.0 → v1.4.0）。
各仓 go.mod 的矩阵内依赖地板同步跟进到新版本号。
**go.sum 的 oagentkit 行已整段删除**，由 CI 的 `go mod tidy` 重算：
新 tag 的内容与任何历史版本都不同，`h1` 必须现算；本地没有 Go 工具链，
且 `/go.mod` 的 dirhash 无法自行复现（zip hash 可复现，gomod hash 不可复现）。
重算依赖 `.github` 的 go-ci 配了 `GOPRIVATE=github.com/oagentkit/*` 直连 VCS：
goproxy.cn 缓存着旧版本，若走 proxy 会拉回**旧代码**并算出旧 hash，
门禁全绿但依赖是错的。
（第二个提交会补上重算好的 go.sum。）
* chore(deps): 依赖地板升到「历史最新 + 0.1.0」
chore(deps): 依赖地板升到「历史最新 + 0.1.0」
本轮做了版本线重置：清空全部历史 tag，按「历史最新 + 0.1.0」重打新版本
（如 llm v0.6.0 → v0.7.0、toolgate v0.6.1 → v0.7.0、agentkit v1.3.0 → v1.4.0）。
各仓 go.mod 的矩阵内依赖地板同步跟进到新版本号。
**go.sum 的 oagentkit 行已整段删除**，由 CI 的 `go mod tidy` 重算：
新 tag 的内容与任何历史版本都不同，`h1` 必须现算；本地没有 Go 工具链，
且 `/go.mod` 的 dirhash 无法自行复现（zip hash 可复现，gomod hash 不可复现）。
重算依赖 `.github` 的 go-ci 配了 `GOPRIVATE=github.com/oagentkit/*` 直连 VCS：
goproxy.cn 缓存着旧版本，若走 proxy 会拉回**旧代码**并算出旧 hash，
门禁全绿但依赖是错的。
（第二个提交会补上重算好的 go.sum。）
* chore(deps): 回填 CI 重算的 go.sum
`h1` 由 CI 里真实的 `go mod tidy` 算出后回填——本地没有 Go 工具链，
且 `/go.mod` 的 dirhash 无法自行复现（zip hash 可复现，gomod hash 不可复现），
所以这是唯一权威来源。
重算依赖 `.github` go-ci 里的 `GOPRIVATE=github.com/oagentkit/*` 直连 VCS：
goproxy.cn 仍缓存着版本线重置前的旧内容，走 proxy 会拉回**旧代码**并算出旧 hash，
门禁全绿但依赖是错的。
验证方式就是本 PR 的 `go mod tidy -diff`：若回填有任何偏差，它会照样报差异。
* chore(deps): 回填 CI 重算的 go.sum
`h1` 由 CI 里真实的 `go mod tidy` 算出后回填——本地没有 Go 工具链，
且 `/go.mod` 的 dirhash 无法自行复现（zip hash 可复现，gomod hash 不可复现），
所以这是唯一权威来源。
重算依赖 `.github` go-ci 里的 `GOPRIVATE=github.com/oagentkit/*` 直连 VCS：
goproxy.cn 仍缓存着版本线重置前的旧内容，走 proxy 会拉回**旧代码**并算出旧 hash，
门禁全绿但依赖是错的。
验证方式就是本 PR 的 `go mod tidy -diff`：若回填有任何偏差，它会照样报差异。
* chore(deps): 回填 CI 重算的 go.sum
`h1` 由 CI 里真实的 `go mod tidy` 算出后回填——本地没有 Go 工具链，
且 `/go.mod` 的 dirhash 无法自行复现（zip hash 可复现，gomod hash 不可复现），
所以这是唯一权威来源。
重算依赖 `.github` go-ci 里的 `GOPRIVATE=github.com/oagentkit/*` 直连 VCS：
goproxy.cn 仍缓存着版本线重置前的旧内容，走 proxy 会拉回**旧代码**并算出旧 hash，
门禁全绿但依赖是错的。
验证方式就是本 PR 的 `go mod tidy -diff`：若回填有任何偏差，它会照样报差异。

- 杂务(deps)：跟进最新 tag

oagentkit/runtime v0.3.1→v0.4.0
go.sum 取 sumdb 权威 h1，仅就地替换目标 mod 两行。

- 杂务(deps)：oekit 依赖升级

concurrency v0.13.1→v0.16.0
姊妹矩阵 oekit 的依赖地板此前被漏掉（上一轮只扫了 oagentkit 内部依赖），本次一并对齐到最新。
升级前已确认 oekit/concurrency v0.13.1..v0.16.0 的 8 个提交全是 feat/docs/chore，
无 breaking/remove 标记。其中 #28 订正了 `WithCooldown(0)` 的语义——
即 llms.txt 里警告过的那个陷阱，升上去正好拿到修正后的行为。
go.sum 的 h1 取自 sumdb，仅就地替换目标 mod 的两行、其余行不动。

- 杂务(deps)：跨仓依赖升级

runtime v0.1.0 → v0.3.1
全 org 跨仓依赖地板统一升级。go.sum 的 h1 取自 sumdb（经 goproxy.cn 代理），
即 `go mod tidy` 会写入的同一个权威值；只就地替换该 mod 的两行、其余行一个字节不动，
不重排全文件（go.sum 行序由 cmd/go 自己维护，手写重排会引入漂移）。

- 杂务(deps)：oekit/concurrency v0.12.0 -> v0.13.1

本仓不使用上游 breaker（熔断只在 llm 仓），v0.13.0 的 #25 修复与
v0.13.1 的 #26（RetryableWithHeaders 头值 OWS 修剪）对本仓无直接影响，
本次为矩阵内版本对齐。
门禁：go mod tidy -diff / build / vet /
test -race / gofmt 全绿。

- 杂务(deps)：oekit 三模块升至最新（pkg v0.13.0 / concurrency v0.12.0 / logx v0.7.0）

拿到上游新增能力：
- concurrency #22 RetryableWithHeaders：403 头感知判定（次级限流 / 主限流耗尽）
- concurrency #23 FanInLimit：受限并发扇出
- concurrency #24 WithTokenClock、#21 Lockout（keyed lockout/penalty）
- logx #12 TraceHandler：给裸 slog.Handler 注入 trace_id
破坏性变更核对（均无影响）：
- logx v0.7.0 ParseLogLevel 签名改为 (Level, error) —— 我们未使用该函数
- concurrency v0.9.0 的 Slot.Panicked 废弃 —— rag 已迁到 Slot.Err + errors.As
门禁：go build / go vet / go test -race 全绿。

- 杂务(deps)：oekit/concurrency v0.6.0 -> v0.9.0

拿到上游显式三态状态机（#17）与 singleflight 可观测折叠（#18），并为本次
breaker 替换评估了语义差异。
用到的子包只有 async / singleflight / syncx —— 上游 breaker 包我们并未引用
（runtime/breaker 是本仓自己的三态实现），所以本次升级零 breaking。
关于 breaker 替换的现状：#17 已落地（closed/open/half-open + 代绑定 + 探测时限 +
开放期失败不延长冷却），但两侧的触发语义仍不对齐，已在上游补两个需求：
- #19 冷却期与探测失联时限共用 probeTimeout，无法独立配置
- #20 缺「连续失败 N 次即熔断」（trip）触发
因此本包暂不删除 —— llm.TestResilientBreakerTrips 钉的是 trip 语义，
上游 v0.9.0 只有速率型触发（dropRatio > 0），现在换会让该测试失败。


- CI：接入 org 共享门禁（规则本体在 oagentkit/.github）
