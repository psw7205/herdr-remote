# Herdr Mobile Chat

[![CI](https://github.com/psw7205/herdr-remote/actions/workflows/ci.yml/badge.svg)](https://github.com/psw7205/herdr-remote/actions/workflows/ci.yml)
[![License: Apache-2.0](https://img.shields.io/badge/License-Apache_2.0-blue.svg)](LICENSE)

> **English summary.** Herdr Mobile Chat (`herdr-remote`) is an open-source, single-user companion for
> [Herdr](https://github.com/herdrdev/herdr) and Claude Code, licensed under Apache-2.0. It lets you read and continue Claude Code sessions
> that are already running in Herdr panes from a phone browser, over localhost or Tailscale Serve.
>
> - **Safe handoff without taking over ownership:** The Bridge never runs or resumes agents itself—Herdr owns the processes and PTYs, new sessions are started only through Herdr's public API, and chat history is read directly from Claude Code's native JSONL transcripts.
> - **Fail-closed input verification:** Before every write (text and Enter), the Bridge re-derives a runtime binding from Herdr's process info, the OS process start time, and Claude Code's per-process session metadata, and refuses to write when the binding does not match. Durable command receipts prevent duplicate dispatch on retries.
> - **Requirements & scope:** macOS, Claude Code, and stock Herdr 0.9.x (socket protocol 22)—no fork or patch is needed. Codex CLI sessions are shown as read-only chat when Herdr's Codex hook reports them.
> - **Stack & docs:** Go Bridge + React/TypeScript/Vite PWA, tested in CI (`go vet`, `go test -race`, `shellcheck`, `vitest`, Vite build). See [CONTRIBUTING.md](CONTRIBUTING.md), [SECURITY.md](SECURITY.md), [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md), and [LICENSE](LICENSE).
>
> This is an independent open-source project, not affiliated with Herdr or Anthropic. The main documentation below is in Korean.

Herdr에서 이미 실행 중인 coding agent를 모바일 브라우저에서 확인하고 같은 session에
입력하는 single-user, single-host client다. Herdr가 process와 PTY를 소유하고,
Chat은 native transcript를 읽어 표시한다. Bridge는 agent를 직접 실행하거나 resume하지 않는다.
repo와 Go module 이름은 `herdr-remote`다.

[Herdr](https://github.com/herdrdev/herdr)는 여러 coding agent를 terminal pane에서 실행하고
관리하는 도구다. 이 repo는 Herdr의 공식 project가 아닌 개인 companion tool이다.

<p align="center">
  <img src="docs/images/sessions.png" width="240" alt="상태별로 묶인 session 목록">
  <img src="docs/images/chat.png" width="240" alt="작업 중인 session의 Chat 화면">
  <img src="docs/images/terminal.png" width="240" alt="같은 pane의 Terminal 화면과 특수 키">
</p>

화면은 익명 sample을 쓰는 dev 전용 fixture page(`web/fixture.html`)에서 캡처했다.

## 현재 지원 범위

| 항목 | 상태 |
| --- | --- |
| Claude Code / macOS | 기존 session 발견, Chat, prompt, interrupt, Terminal fallback |
| 대화 복구 | incremental JSONL, snapshot/replay/live, Bridge 재시작 뒤 복구 |
| 입력 보호 | Bridge의 binding 재확인(text 전·Enter 전), durable command receipt, 같은 command 재전송 방지 |
| 모바일 UI | 상태별 session 목록, Chat, light/dark theme, code·답변 복사, turn 작업 시간, 선택한 글 인용, 입력창 아래 폴더·branch, 특수 키가 있는 Terminal, 작업 중 화면 꺼짐 방지, PWA. Terminal 선택 인용은 mouse·trackpad만. 실기기 keyboard와 설치형 PWA는 미검증 |
| Tailnet | Serve 경유 소유자 phone에서 Chat·prompt·Terminal 확인. 화면 잠금·네트워크 전환 뒤 reconnect와 다른 사용자 거부의 실측은 미검증 |
| Codex CLI | Herdr Codex hook이 보고한 session의 rollout을 read-only Chat으로 표시(ADR-038). prompt·interrupt·Terminal은 미지원. 실제 Herdr Codex pane에서는 미실측 |
| 새 session 생성 | `-project-root` 아래 Git repo의 새 workspace나 열린 workspace의 새 tab에서 Herdr로 Claude를 시작(ADR-037). 격리 Herdr에서 실측, 실기기는 사용 중 확인 |
| 변경된 파일 | session 폴더의 Git 변경 목록, +/− 줄 수, 파일별 diff를 read-only로 표시(ADR-016). 수정·commit·push는 없다. Bridge host에 git 2.31 이상이 필요하다 |
| Tool card | Claude tool 호출을 Chat에 compact group으로 보이고 입력·결과를 펼쳐 본다(ADR-039). 상세는 8 KiB까지. Codex는 미지원. 실제 session에서는 미실측 |
| Attachment·notification | 미구현 |

Claude의 localhost handoff와 Bridge 재시작 복구는 실제 process에서 검증했다.
남은 개발 작업은 [GitHub Issues](https://github.com/psw7205/herdr-remote/issues)에 있다.

## 기술 스택

- Frontend: React + TypeScript + Vite, pnpm
- Bridge: Go `net/http`, `coder/websocket`, `fsnotify`, `log/slog`
- Terminal: xterm.js의 visible ANSI snapshot 표시
- Toolchain: `mise.toml`
- Persistence: command receipt만 disk에 보존. conversation DB·Redis·broker 없음

## 사전 조건

| 항목 | 조건 |
| --- | --- |
| OS·agent | macOS에서 Herdr pane으로 실행 중인 Claude Code interactive session. Claude 입력에는 Herdr integration hook이 필요 없다. Codex CLI의 read-only Chat에는 Herdr Codex integration hook이 필요하다(`herdr integration status`로 확인) |
| Herdr | stock Herdr 0.9.x(socket protocol 22) server가 실행 중이어야 한다. fork·patch·Rust toolchain은 필요 없다 |
| Toolchain | [`mise`](https://mise.jdx.dev). Go·Node.js·pnpm version은 `mise.toml`이 고정한다 |
| Tailscale | 모바일 원격 접속에만 필요하다. Bridge host와 mobile device가 같은 tailnet에 로그인돼 있어야 한다 |

Bridge는 Herdr가 꺼졌을 때 대신 시작하지 않는다. 입력 전 `runtime_binding` 검증은 Bridge가 직접 한다.
Herdr의 process 정보, OS process 시작 시각, Claude Code가 process마다 쓰는 session metadata를 대조해
binding을 만들고, prompt는 text 전과 Enter 전에 다시 확인한다([ADR-040](docs/adr.md#adr-040--입력-검증을-bridge로-옮기고-stock-herdr-api로-전송한다)).
process 시작 시각은 macOS에서만 읽으므로 다른 OS에서는 입력과 Terminal이 fail closed한다. stock Herdr를
그대로 쓰므로 `herdr update`가 입력을 끄지 않는다. Herdr나 Claude Code를 갱신한 뒤에는 `doctor`로 확인한다.

## 빠른 시작

먼저 localhost에서 동작을 확인한다.

1. Herdr server가 실행 중이고(`herdr status server`) Claude Code가 Herdr pane에서 실행 중인지 확인한다.
   설치된 stock Herdr를 그대로 쓴다. 실행 중인 Herdr server를 종료하지 않는다.
2. 저장소 root에서 client를 build하고 `doctor`로 확인한 뒤 Bridge를 실행한다.

   ```sh
   mise install
   mise exec -- pnpm --dir web install --frozen-lockfile
   mise exec -- pnpm --dir web build

   export HERDR_SOCKET_PATH="$(herdr status server | sed -n 's/^socket: *//p')"
   test -S "$HERDR_SOCKET_PATH"
   mise exec -- go run ./cmd/doctor -socket "$HERDR_SOCKET_PATH"
   mise exec -- go run ./cmd/bridge -herdr-socket "$HERDR_SOCKET_PATH"
   ```

3. 같은 machine의 브라우저에서 [http://127.0.0.1:8787](http://127.0.0.1:8787)로 접속한다.

`doctor`는 read-only이며 transcript 원문이나 binding token을 출력하지 않는다. 종료 코드 0은
조회 성공이고, 모든 handoff acceptance의 완료를 의미하지 않는다. 출력은 `herdr_version`, `herdr_protocol`,
`write_enabled`, `terminal_mirror_enabled`, `blockers`, agent별 `verified_binding`, `tailnet`이다.
`write_enabled`는 이 OS에서 process 시작 시각을 읽을 수 있고 Herdr가 `pane.process_info`에 답했다는 뜻이다.
`blockers`가 비어 있고 `write_enabled`와 대상 agent의 `verified_binding`이 참인지 확인한다. `doctor`의 `-claude-dir`는
Bridge와 같은 값으로 둔다.
Tailnet을 아직 설정하지 않았어도 blocker는 아니다. localhost 전용 사용도 지원 범위다.

Vite hot reload와 변경별 검증 절차는 [CONTRIBUTING.md](CONTRIBUTING.md)에 있다.

## Tailnet 접속

원격 경로는 Tailscale Serve 하나다([ADR-024](docs/adr.md#adr-024--tailnet을-primary-security-boundary로-사용한다)).
Bridge는 항상 loopback에만 bind하고, Serve가 tailnet HTTPS 요청을 Bridge로 proxy한다.

1. Tailscale 관리 화면의 DNS 설정에서 MagicDNS와 **HTTPS Certificates**를 활성화한다.
   tailnet마다 한 번만 필요하다.
2. Bridge host에서 Serve를 켠다. `8787`은 Bridge `-listen` port다.

   ```sh
   tailscale serve --bg 8787
   ```

   tailnet에서 Serve를 처음 쓰면 CLI가 활성화 URL을 안내한다. Funnel은 켜지 않는다.
3. Bridge를 (재)시작한다. `-tailnet-host`와 `-tailnet-login`은 기본값 `auto`이므로 추가 flag가
   필요 없다. Bridge는 시작할 때 한 번 `tailscale status --json`을 읽어 host와 소유자 login을
   정하고, host와 login이 모두 확정된 경우에만 `https://<tailnet-host>`를 Origin allowlist에
   추가한다. 시작 log에 확정된 host·login과 그 출처가 남는다. Tailscale 상태를 바꾼 뒤에는
   Bridge를 재시작해야 반영된다.
4. `doctor`를 다시 실행해 `tailnet.issues`가 비어 있는지 확인한다. `issues`는 문제마다 조치
   방법을 적는다. Bridge `-listen`이 `127.0.0.1:8787`이 아니면 같은 주소를 `-bridge-listen`으로
   넘긴다. 그렇지 않으면 Serve proxy 확인(`serve_proxy`)이 거짓 음성이 된다. CLI 경로는 Bridge와
   같이 `-tailscale-bin`으로 명시할 수 있다. Funnel이 켜져 있거나, identity header 없이 Bridge에
   닿는 Serve TCP forward(`--tcp`/`--tls-terminated-tcp`)가 있으면 top-level blocker다. 둘 다
   `--bg` 없이 실행한 foreground 설정까지 확인하고, TCP forward는 `--service`로 만든 Tailscale
   Service 설정도 확인한다. MagicDNS host를 얻지 못해도 이 두 검사는 수행한다.
5. 소유자 계정으로 로그인한 mobile device에서 `https://<tailnet-host>`에 접속한다. 화면 잠금·
   네트워크 전환 뒤 WebSocket reconnect는 아직 실기기에서 검증하지 않았다.

Tailscale CLI가 없거나 실패하거나 Tailscale이 실행 중이 아니면 Bridge는 종료하지 않고
localhost 전용으로 동작한다. 단, `-tailnet-host`를 명시했는데 `auto` login만 확정하지 못했다면
host는 유지하되 모든 tailnet 요청을 거부한다. tagged node처럼 소유 사용자 login이 없을 때도
같다. 이때는 `-tailnet-login`으로 소유자를 명시한다. login이 없는 동안 `-origins`에 넣은
tailnet HTTPS Origin은 경고 log와 함께 제외되고 Bridge는 계속 시작한다.

### 보안 경계

Bridge는 Serve가 검증해 추가한 `Tailscale-User-Login`을 소유자 login과 대조한다. 다른
사용자나 누락된 identity는 읽기·제어 모두 거부한다. HTTP mutation과 WS는 exact Origin도
검사한다. Serve는 client의 `Host`를 그대로 넘기므로 Bridge는 `X-Forwarded-*`나
`Tailscale-User-*` header가 있는 요청을 `Host`와 무관하게 tailnet 요청으로 보고, tailnet host와
소유자 login이 확정되지 않았으면 거부한다. 그래서 Serve 외의 local reverse proxy를 앞에 두는
구성은 지원하지 않는다. 모든 응답은 frame 삽입을 금지한다. 자체 password/OAuth/JWT는 없다.
network 경계도 좁히도록 tailnet ACL/grant로 Bridge host의 HTTPS 접근을 필요한 device로 제한한다. [Serve identity 동작](https://tailscale.com/docs/features/tailscale-serve)과
[Tailscale 접근 정책](https://tailscale.com/docs/features/access-control/acls)을 참고한다.

## Bridge 설정

| Flag | 기본값·역할 |
| --- | --- |
| `-herdr-socket` | `$HOME/.config/herdr/herdr.sock`. 다른 named session은 명시적으로 지정 |
| `-claude-dir` | `$HOME/.claude`. Claude native transcript root. binding 검증에 쓰는 `sessions/<pid>.json`도 여기서 읽는다 |
| `-codex-dir` | `$HOME/.codex`. Codex home. `sessions/` 아래 rollout만 read-only로 읽는다 |
| `-receipts-dir` | `$HOME/.local/state/herdr-remote/receipts`. durable command receipts |
| `-listen` | `127.0.0.1:8787`. loopback만 허용 |
| `-static` | `web/dist`. 시작 시 `index.html` 존재 확인 |
| `-origins` | `http://127.0.0.1:8787`. comma-separated exact Origin 목록. 지정하면 기본값을 대체하므로 localhost 접속이 필요하면 `http://127.0.0.1:8787`도 직접 포함한다. Tailnet Origin은 host와 login이 모두 확정되면 자동 추가된다 |
| `-tailnet-host` | `auto`: `Self.DNSName`에서 끝의 점을 제거한 값. `off`: Tailnet 요청을 받지 않는 localhost 전용. 그 밖의 값은 Serve DNS host로 사용 |
| `-tailnet-login` | `auto`: 이 Tailscale node를 소유한 사용자 login. 명시 값은 Serve로 접근할 수 있는 단일 사용자 login |
| `-tailscale-bin` | Tailscale CLI 경로. 비우면 PATH, 이어서 알려진 설치 경로에서 찾는다 |
| `-project-root` | 없음. 반복 가능한 절대 경로. root가 Git repo면 root 하나, 아니면 바로 아래 한 단계의 Git repo가 새 session 후보다. hidden directory와 실제 경로가 root 밖인 symlink는 제외한다. 없으면 새 workspace는 만들 수 없고 열린 workspace에 새 tab만 연다 |

전체 flag는 `mise exec -- go run ./cmd/bridge -h`로 확인한다.
`-herdr-socket`은 CLI flag이며, 위 예시의 `HERDR_SOCKET_PATH`는 shell이 전달하는 값이다.

## 데이터와 lifecycle

```text
기존 Herdr agent → native transcript → Go Bridge → Chat
Chat command → durable receipt → Bridge binding 재확인 → Herdr pane 입력 → 기존 PTY
```

동작 규칙과 invariant는 [Architecture](docs/architecture.md#8-invariants)가 기준이다. 운영에서 알아 둘 것:

- `delivery_unknown`은 자동 재전송하지 않는다. 전달 여부는 Chat의 native transcript나 Terminal에서 확인한다.
- receipts directory를 지우면 오래된 command ID의 재수락을 막는 근거가 사라진다.
- WS 종료나 Bridge 재시작은 Herdr process를 중단하지 않는다.
- 새 session은 agent 인자 없이 pane의 사용자 shell에서 시작하므로 permission mode 등은 shell alias·설정을
  따른다. 처음 여는 폴더의 신뢰 확인 화면은 PC의 Herdr에서 수락한다.

## 운영과 알려진 제한

정적 파일 변경은 `pnpm --dir web build`, Go 변경은 binary 재빌드와 **Bridge만의 재시작**이
필요하다. Bridge 재시작은 Herdr와 agent process를 중단하지 않는다.

### Bridge 상시 실행

| 명령 | 동작 |
| --- | --- |
| `mise run build` | `web/dist`와 `bin/herdr-remote-bridge`를 build |
| `mise run install` | build 뒤 `$PREFIX/bin/herdr-remote-bridge`(기본 `~/.local`)에 설치. 직전 binary는 `.prev`로 남긴다. build한 binary의 VCS stamp가 없거나 HEAD와 다르면 `web/dist`를 바꾸거나 설치하기 전에 멈춘다 |
| `mise run redeploy` | vet·test 통과 뒤 install, LaunchAgent를 plist로 다시 등록해 시작, health 확인. install의 stamp 검사를 함께 한다. macOS는 LaunchAgent를 bootstrap 때 기록한 실행 파일 identity에 묶으므로 binary를 바꾼 뒤 `kickstart`만 하면 launch constraint 위반으로 죽는다. 응답이 없으면 `.prev`로 되돌리고 다시 등록한다. 응답한 Bridge가 HEAD와 `web/dist`를 실행하지 않으면 실패로 끝낸다 |
| `mise run status` | HEAD, 설치된 binary, `web/dist`, 응답하는 Bridge의 revision과 client build를 한 줄씩 보인다. 실행 중인 Bridge가 HEAD·`web/dist`와 다르거나 응답이 없으면 1로 끝난다. `running none client none`은 응답은 있지만 `bridge` 필드가 없는 경우(이전 Bridge나 다른 service)이고, 요청 자체가 실패하면 `did not answer`다 |
| `mise run stop` | LaunchAgent를 내린다(`launchctl bootout`). 이미 내려가 있으면 안내만 한다. 내린 뒤 `redeploy`를 쓰려면 먼저 `start`한다 |
| `mise run start` | 내려간 LaunchAgent를 `~/Library/LaunchAgents/<label>.plist`(또는 `HERDR_REMOTE_LAUNCHD_PLIST`)로 올리고 Bridge를 시작해 health를 확인한다. 이미 올라가 있으면 실행만 보장한다 |
| `mise run restart` | build 없이 `stop` 뒤 plist를 다시 올려 시작한다. `ProgramArguments`만 바꿨을 때 쓴다 |

`redeploy`·`stop`·`start`·`restart`는 macOS `launchd` 전용이며, `redeploy`는 LaunchAgent가 설치한 binary를
실행할 때만 진행한다. 다른 process manager는 `install` 뒤 직접 재시작한다. 되돌리는 것은 binary뿐이고 `web/dist`는 새
build로 남는다.

LaunchAgent는 [`contrib/launchd/herdr-remote.plist.example`](contrib/launchd/herdr-remote.plist.example)을
`~/Library/LaunchAgents/herdr-remote.plist`로 복사하고 `__HOME__`·`__REPO__`를 절대 경로로 바꾼 뒤
등록한다. `-project-root`, `-tailnet-host` 같은 flag는 `ProgramArguments`에 추가하고, 바꾼 뒤에는
`mise run restart`로 다시 올린다.

### 실행 중인 version 확인

release tag 없이 Git revision이 version이다. `go build`는 checkout의 `vcs.revision`·`vcs.modified`를 binary에
심고, web build는 bundle hash를 `web/dist/index.html`의 `herdr-build` meta와 service worker cache 이름에 함께
적는다. Bridge는 두 값을 `GET /api/sessions`의 `bridge`와 시작 로그에 보고한다.

- 세션 목록 제목 아래에 Bridge의 short revision이 보인다. `-dirty`는 untracked 파일을 포함해 변경이 있는 tree에서
  build했다는 뜻이고, `dev`는 `go run`으로 띄워 stamp가 없다는 뜻이다.
- 설치된 client build가 열려 있는 화면과 다르면 목록 위에 새로고침 안내가 뜬다.
- 터미널에서는 `mise run status`가 같은 값을 HEAD와 비교한다. 설치된 binary 파일과 실행 중인 process는 다를 수
  있으므로 실행 중인 값은 API 응답에서만 읽는다.
- Go는 `.git` directory가 있는 checkout에서만 이 checkout의 stamp를 심는다. git worktree(`.git`이 파일)에서 build하면
  stamp가 없거나 바깥 checkout의 revision이 들어가므로 `install`·`redeploy`는 build 전에 멈춘다. 배포는 main checkout에서 한다.

```sh
mkdir -p ~/.local/state/herdr-remote
launchctl bootstrap gui/$(id -u) ~/Library/LaunchAgents/herdr-remote.plist
```

label·설치 경로·health URL이 기본값과 다르면 gitignore된 `mise.local.toml`에 둔다.

```toml
[env]
HERDR_REMOTE_LAUNCHD_LABEL = "com.example.herdr-remote"
PREFIX = "{{env.HOME}}/opt/herdr-remote"
HERDR_REMOTE_HEALTH_URL = "http://127.0.0.1:8788/api/sessions"
```

`launchd`는 PATH가 최소한이고 macOS에서는 Tailscale CLI가 app bundle wrapper로만 있을 수
있으므로, 자동 탐색이 실패하면 `-tailscale-bin`으로 CLI 경로를 지정한다.

Herdr live handoff는 테스트에서 agent PID·native session을 보존했지만 terminal ID를
재발급했고 desktop client가 끊긴 동안 geometry를 기본 120×40으로 변경했다. 이 동작은
mobile Terminal의 resize와 별개다. 검증 절차는 [CONTRIBUTING](CONTRIBUTING.md#실제-handoff-검증)을
따른다.

### 진단 출력 공유

`doctor` JSON과 Bridge log에는 tailnet host, 소유자 login, socket·transcript 절대 경로가 들어갈 수
있다. issue 등에 붙일 때는 이 값을 `<tailnet-host>`, `<login>`, `<path>` 같은 placeholder로 바꾼다.
prompt와 transcript 본문은 log에 쓰지 않는다.

## 문서

| 문서 | 용도 |
| --- | --- |
| [AGENTS.md](AGENTS.md) | agent 작업 규칙과 제품 불변식 |
| [CONTRIBUTING.md](CONTRIBUTING.md) | 개발 server, 검증, issue·PR 정책 |
| [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md) | 커뮤니티 행동 강령 (Contributor Covenant 2.1) |
| [SECURITY.md](SECURITY.md) | 취약점 비공개 신고와 보안 범위 |
| [PRD](docs/prd.md) | 제품 요구와 범위 |
| [ADR](docs/adr.md) | architecture 결정 |
| [Architecture](docs/architecture.md) | 결정을 조합한 runtime 구조, data flow, invariant |
| [Issues](https://github.com/psw7205/herdr-remote/issues) | 남은 개발 작업과 완료 기준. label `P0`~`P2`는 우선순위 |

로컬 조사·실측 상세는 Git에서 제외한 `docs/records/`에 보관한다. 공개 문서에는 현재 동작과
재사용할 결론을, commit·PR에는 식별 정보 없는 검증 요약을 남긴다.

## License

[Apache License 2.0](LICENSE)
