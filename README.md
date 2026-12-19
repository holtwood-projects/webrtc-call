**English** | [中文](#chinese)

<a id="top"></a>

# WebRTC Call

A small browser-native WebRTC calling demo. The frontend is one dependency-free HTML file; the backend is a minimal Go WebSocket signaling service. It is built for learning how `RTCPeerConnection`, `RTCDataChannel`, and signaling fit together.

It pairs with [webrtc-signaling](https://github.com/holtwood-projects/webrtc-signaling), which explores the more production-style backend side of the same problem.

| Join a room | 1v1 call |
| --- | --- |
| ![Join a room](docs/screenshots/join.png) | ![1v1 call](docs/screenshots/call.png) |

## What it does

- 1v1 and small mesh audio/video calls in the browser
- Camera and microphone toggles
- Screen sharing through `getDisplayMedia`
- Text chat over `RTCDataChannel`, without relaying chat through the server
- Room membership, WebSocket heartbeat, reconnect backoff, and simple rate limiting
- Origin checks, security headers, health checks, and graceful shutdown in the Go service

Media uses peer-to-peer SRTP. The Go server only carries signaling messages; it does not forward audio or video.

Mesh means every participant connects to every other participant. This is fine for one-to-one calls and small rooms of about 2–4 people, not for large meetings. No TURN relay is configured by default, so peers behind strict or symmetric NAT may fail to connect. You can point the client at an external TURN server; see [Configuration](#configuration).

## Run locally

Requires Go 1.22 or newer.

```bash
go run ./cmd/server
# or: make run
```

Open <http://localhost:8080> in two tabs or windows, choose the same room name and different nicknames, and allow camera/microphone access.

Browsers only allow `getUserMedia` on `localhost` or HTTPS. If you test from another device on the LAN using `http://192.168.x.x:8080`, either mark that origin as secure in Chrome's developer flags or, preferably, put HTTPS in front of the service.

## How signaling works

Clients connect to `/ws` with JSON messages. The server joins them to rooms and routes SDP offers, answers, and ICE candidates to the target peer. After the WebRTC connection is established, audio/video and data-channel chat flow directly between browsers.

```text
browser A ──WebSocket signaling──> Go server <──WebSocket signaling── browser B
browser A <────────────── P2P media + DataChannel ──────────────> browser B
```

## Signaling protocol

All messages are JSON and use `type` for dispatch.

### Client → server

| `type` | Required fields | Meaning |
| --- | --- | --- |
| `join` | `room`, `from` | join a room |
| `leave` | — | leave the current room |
| `ping` | — | heartbeat |
| `offer` | `to`, `sdp` | send an SDP offer |
| `answer` | `to`, `sdp` | send an SDP answer |
| `candidate` | `to`, `candidate` | send an ICE candidate |
| `hangup` | `to` | end the call with one peer |

Example:

```json
{"type":"join","room":"demo","from":"user-1"}
```

### Server → client

| `type` | Meaning |
| --- | --- |
| `joined` | join confirmation |
| `room_members` | full room-member list after a change |
| `pong` | heartbeat reply |
| `error` | protocol error, with `code` and `error` |

`offer`, `answer`, `candidate`, and `hangup` are routed to the target peer with the sender's `from` field filled in.

### Error codes

| Code | Meaning |
| --- | --- |
| `invalid_id` | user ID is empty, too long, or contains unsupported characters |
| `invalid_room` | room name is empty, too long, or contains control characters |
| `invalid_join` | the join message did not include the required room or user ID |
| `duplicate_id` | the same user ID already exists in the room |
| `identity_locked` | the client tried to change the ID already bound to this connection |
| `room_full` | the room reached its hard-coded member limit of 50 |
| `room_limit_reached` | the server reached its hard-coded global room limit of 1000 |
| `already_joined` | the client must leave its current room before joining another |
| `not_joined` | signaling was sent before joining a room |
| `room_missing` | the room no longer exists |
| `invalid_target` / `target_not_found` | the target ID is invalid or no longer in the room |
| `membership_lost` | this connection is no longer registered in the room |
| `rate_limited` | more than 30 messages in the server's fixed one-second window |
| `unknown_type` | unsupported message type |

## Configuration

| Variable | Default | Meaning |
| --- | --- | --- |
| `ADDR` | `:8080` | HTTP/WebSocket listen address |
| `WS_ALLOWED_ORIGINS` | empty | comma-separated Origin allowlist; `*` allows all |
| `SIGNAL_JWT_SECRET` | empty | shared JWT secret with `webrtc-signaling`; when set, clients must connect with a join token |
| `STUN_URLS` | `stun:stun.l.google.com:19302` | comma-separated STUN URLs |
| `TURN_URLS` | empty | comma-separated TURN URLs for an external TURN server |
| `TURN_USERNAME` | empty | username shared by the configured TURN URLs |
| `TURN_CREDENTIAL` | empty | credential shared by the configured TURN URLs |

When `SIGNAL_JWT_SECRET` is empty, token checking is skipped. That is convenient locally but not suitable for a public deployment.

Before starting a call, the frontend fetches `GET /api/ice-servers` and uses the returned list in every `RTCPeerConnection`. TURN is not bundled; `TURN_URLS` must point at a server you operate or rent, for example `turn:turn.example.com:3478?transport=udp`. The endpoint necessarily exposes the configured credential to browsers, so prefer short-lived TURN credentials and do not reuse an important static password.

## Docker and public deployment

```bash
docker compose -f deploy/docker/docker-compose.yml up -d --build
```

For a public server, use HTTPS, set a precise Origin allowlist, and normally enable join-token checking:

```bash
WS_ALLOWED_ORIGINS=https://call.example.com \
SIGNAL_JWT_SECRET="$SIGNAL_JWT_SECRET" \
ADDR_PORT=8080 \
docker compose -f deploy/docker/docker-compose.yml up -d --build
```

`ADDR_PORT` is only the host port used by the compose file. Users then enter through a URL carrying a token issued by `webrtc-signaling`:

```text
https://call.example.com/?token=<signaling-issued-jwt>
```

A Caddy reverse proxy is enough for TLS and WebSocket forwarding:

```caddy
call.example.com {
    reverse_proxy 127.0.0.1:8080
}
```

Remember the honest limits: no bundled TURN server, no built-in user system, and mesh bandwidth cost growing quickly with room size.

## Development

```bash
make run     # local server
make test    # tests with -race
make vet     # go vet
make fmt     # format
make build   # build
```

The frontend intentionally stays in `web/index.html` without npm, a bundler, or a framework. Please keep it that way; the project is meant to expose the native WebRTC API rather than hide it.

## License

[MIT](LICENSE)

---

<a id="chinese"></a>
[English](#top) | **中文**

# WebRTC Call

一个小型浏览器原生 WebRTC 通话示例。前端只有一个不依赖框架的 HTML 文件，后端是用 Go 写的极简 WebSocket 信令服务。项目主要用来学习 `RTCPeerConnection`、`RTCDataChannel` 和信令流程如何拼在一起。

它和 [webrtc-signaling](https://github.com/holtwood-projects/webrtc-signaling) 是姊妹项目；后者更偏生产风格的后端工程实践。

| 加入房间 | 1v1 通话 |
| --- | --- |
| ![加入房间](docs/screenshots/join.png) | ![1v1 通话](docs/screenshots/call.png) |

## 能做什么

- 浏览器内 1v1 和小规模 Mesh 音视频通话
- 麦克风、摄像头开关
- 通过 `getDisplayMedia` 共享屏幕
- 通过 `RTCDataChannel` 点对点文字聊天，不占用信令服务器带宽
- 房间成员管理、WebSocket 心跳、断线重连和简单限流
- Go 服务带 Origin 检查、安全响应头、健康检查和优雅关闭

媒体流使用 P2P SRTP。Go 服务只传信令，不转发音频或视频。

Mesh 意味着每个人都要和其他人分别建立连接，因此适合 1v1 或约 2–4 人的小房间，不适合大型会议。默认没有配置 TURN 中继，严格 NAT 或对称 NAT 下的双方可能连不上。可以接入外部 TURN 服务，见[配置](#配置)。

## 本地运行

需要 Go 1.22 或更高版本。

```bash
go run ./cmd/server
# 或：make run
```

在两个标签页或窗口里打开 <http://localhost:8080>，输入相同房间名和不同昵称，并允许摄像头 / 麦克风权限。

浏览器只允许在 `localhost` 或 HTTPS 下调用 `getUserMedia`。如果要用 `http://192.168.x.x:8080` 在局域网多设备测试，要么在 Chrome 开发者选项里把该地址标记为安全来源，要么更推荐地在服务前面加 HTTPS。

## 信令如何工作

客户端通过 `/ws` 收发 JSON 消息。服务器负责加入房间，并把 SDP offer、answer 和 ICE candidate 路由给目标 peer。WebRTC 连接建立后，音视频和 DataChannel 聊天都直接在浏览器之间传输。

```text
浏览器 A ──WebSocket 信令──> Go 服务 <──WebSocket 信令── 浏览器 B
浏览器 A <────────────── P2P 媒体流 + DataChannel ──────────────> 浏览器 B
```

## 信令协议

所有消息都是 JSON，用 `type` 区分动作。

### 客户端 → 服务器

| `type` | 必需字段 | 含义 |
| --- | --- | --- |
| `join` | `room`, `from` | 加入房间 |
| `leave` | — | 离开当前房间 |
| `ping` | — | 心跳 |
| `offer` | `to`, `sdp` | 发送 SDP Offer |
| `answer` | `to`, `sdp` | 发送 SDP Answer |
| `candidate` | `to`, `candidate` | 发送 ICE Candidate |
| `hangup` | `to` | 与指定 peer 挂断 |

示例：

```json
{"type":"join","room":"demo","from":"user-1"}
```

### 服务器 → 客户端

| `type` | 含义 |
| --- | --- |
| `joined` | 加入成功 |
| `room_members` | 房间成员变化后的完整列表 |
| `pong` | 心跳回复 |
| `error` | 协议错误，包含 `code` 和 `error` |

`offer`、`answer`、`candidate` 和 `hangup` 会被路由到目标 peer，并由服务器补上发送者的 `from` 字段。

### 错误码

| 错误码 | 含义 |
| --- | --- |
| `invalid_id` | 用户 ID 为空、过长或包含非法字符 |
| `invalid_room` | 房间名为空、过长或包含控制字符 |
| `invalid_join` | join 消息缺少必需的房间名或用户 ID |
| `duplicate_id` | 房间里已有相同用户 ID |
| `identity_locked` | 尝试修改当前连接已经绑定的用户 ID |
| `room_full` | 房间人数达到代码内固定上限 50 |
| `room_limit_reached` | 全局房间数达到代码内固定上限 1000 |
| `already_joined` | 已在房间中，必须先离开再加入其他房间 |
| `not_joined` | 尚未加入房间就发送信令 |
| `room_missing` | 房间已不存在 |
| `invalid_target` / `target_not_found` | 目标 ID 非法，或目标已不在房间 |
| `membership_lost` | 当前连接已不再登记为该房间成员 |
| `rate_limited` | 服务端按固定 1 秒窗口统计，超过 30 条消息 |
| `unknown_type` | 不支持的消息类型 |

## 配置

| 变量 | 默认值 | 含义 |
| --- | --- | --- |
| `ADDR` | `:8080` | HTTP/WebSocket 监听地址 |
| `WS_ALLOWED_ORIGINS` | 空 | 逗号分隔的 Origin 白名单；`*` 表示全部允许 |
| `SIGNAL_JWT_SECRET` | 空 | 与 `webrtc-signaling` 共享的 JWT 密钥；设置后连接必须携带 join token |
| `STUN_URLS` | `stun:stun.l.google.com:19302` | 逗号分隔的 STUN 地址 |
| `TURN_URLS` | 空 | 外部 TURN 服务地址，支持逗号分隔 |
| `TURN_USERNAME` | 空 | 这些 TURN 地址共用的用户名 |
| `TURN_CREDENTIAL` | 空 | 这些 TURN 地址共用的凭据 |

`SIGNAL_JWT_SECRET` 为空时会跳过 token 校验。本地开发方便，但不适合公开部署。

开始通话前，前端会请求 `GET /api/ice-servers`，并把返回列表用于每个 `RTCPeerConnection`。项目不内置 TURN 服务；`TURN_URLS` 必须指向你自建或租用的服务，例如 `turn:turn.example.com:3478?transport=udp`。这个接口必然会把配置好的凭据返回给浏览器，因此更推荐短期 TURN 凭据，也不要复用重要的静态密码。

## Docker 和公开部署

```bash
docker compose -f deploy/docker/docker-compose.yml up -d --build
```

公开部署时，应使用 HTTPS、设置明确的 Origin 白名单，并通常启用 join-token 校验：

```bash
WS_ALLOWED_ORIGINS=https://call.example.com \
SIGNAL_JWT_SECRET="$SIGNAL_JWT_SECRET" \
ADDR_PORT=8080 \
docker compose -f deploy/docker/docker-compose.yml up -d --build
```

`ADDR_PORT` 只是 compose 文件映射到宿主机的端口。用户随后通过带有 `webrtc-signaling` 签发 token 的 URL 进入：

```text
https://call.example.com/?token=<signaling-issued-jwt>
```

Caddy 可以同时处理 TLS 和 WebSocket 转发：

```caddy
call.example.com {
    reverse_proxy 127.0.0.1:8080
}
```

边界需要再说一遍：不内置 TURN 服务、没有内置用户系统，Mesh 带宽开销也会随人数快速增长。

## 开发

```bash
make run     # 本地服务
make test    # 带 -race 的测试
make vet     # go vet
make fmt     # 格式化
make build   # 构建
```

前端刻意保留在 `web/index.html`，不引入 npm、打包器或框架。请保持这个形态；项目的目的正是直接展示原生 WebRTC API。

## 许可证

[MIT](LICENSE)
