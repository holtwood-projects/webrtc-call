# CHANGELOG

## Unreleased

- 新增可配置 ICE 服务：服务端通过 `STUN_URLS` / `TURN_URLS` / `TURN_USERNAME` / `TURN_CREDENTIAL` 生成 `GET /api/ice-servers`，前端通话前动态读取，可接入外部 TURN 服务；默认行为仍只使用公共 STUN。
- 安全：WebSocket 信令支持共享 JWT 校验。配置 `SIGNAL_JWT_SECRET`（与 webrtc-signaling 同值）后，连接必须携带 signaling 签发的 join-token（`?token=`），且只能加入 token 绑定的房间；未配置则保持本地开发模式。
- 修复 Docker 部署时 `SIGNAL_JWT_SECRET` 未透传到容器、导致 README 宣传的鉴权被静默跳过的问题（`deploy/docker/docker-compose.yml`）。
- 文档与代码对齐：README 配置示例补充 `SIGNAL_JWT_SECRET`，删除"无任何鉴权"的过时声明；AGENTS.md 的环境变量清单同步更新。
- 客户端 ID 改用 `crypto.randomUUID()` 安全随机生成（原 `Math.random()` 可预测）

## 2.2.0 (2026-08-31)

仓库更名为 webrtc-call，重新定位为浏览器端通话客户端：

- 仓库名与模块路径由 webrtc-demo 改为 webrtc-call，与姊妹项目 webrtc-signaling 形成「前端通话客户端 ↔ 后端信令服务」的对照
- README 更新定位说明并补充姊妹项目对照
- 前端标题更新为 WebRTC Call

## 2.1.0 (2026-08-21)

重新定位为个人练手业余项目：

- README 更新定位说明，明确非生产用途与已知局限
- LICENSE 版权署名改为 vibe-knight
- 后端注释统一为中文
- 清理工程残留（Dockerfile Go 版本对齐 go.mod、.gitignore/.dockerignore 移除已删除目录引用）

## 2.0.0 (2026-08-07)

重构为轻量单文件架构：

- 移除 OpenSpec 规范流程、VitePress 文档站、e2e 测试、前端工程化代码
- 前端从 28 文件压缩为单文件 `web/index.html`
- 后端移除 `/config.js` 端点，简化为纯信令 + 静态文件服务
- 新增 DataChannel 聊天、屏幕共享
- 新增断线指数退避重连
- CI 精简为 Go build + test + vet
- Makefile 去掉 golangci-lint 依赖

## 1.0.0

- WebSocket 信令服务（Go + gorilla/websocket）
- 原生 JS 前端（控制器分层、状态管理、单元测试）
- 音视频通话、DataChannel 聊天、屏幕共享
- Docker 部署、VitePress 文档站、OpenSpec 规范管理
