## 요약 / Summary
<!-- 무엇을 왜 바꿨는지 적어 주세요. 관련 issue가 있으면 `Closes #N` 또는 `#N`으로 연결합니다. -->

## 검증 / Verification
<!-- [CONTRIBUTING.md](https://github.com/psw7205/herdr-remote/blob/main/CONTRIBUTING.md#변경별-검증)에 따라 실행한 명령과 결과를 적어 주세요. -->
- [ ] Go Bridge: `mise run vet`, `mise run test`
- [ ] Web / PWA: `mise exec -- pnpm --dir web test`, `mise exec -- pnpm --dir web build`
- [ ] Scripts: `mise exec -- shellcheck scripts/*.sh scripts/mobile-e2e/*.sh`
- [ ] Docs: `git diff --check`, relative links 확인

## 체크리스트 / Checklist
- [ ] 한 가지 논리적 변경에 집중했습니다.
- [ ] [AGENTS.md](https://github.com/psw7205/herdr-remote/blob/main/AGENTS.md)의 제품 불변식과 코드 경계를 유지했습니다.
- [ ] transcript 원문, 실제 prompt, binding token, 개인 식별 정보·절대 경로를 포함하지 않았습니다.
- [ ] architecture·protocol·persistence·security 의미가 바뀌었다면 `docs/adr.md`와 `docs/architecture.md`를 함께 갱신했습니다.
