# Sources of the copies in measure/mybooks/

Source commit (old forge clone `/home/user/forge-for-qafactory`, full, clean tree at the copy: `git status --short` empty): 07ac5f506c13d306b8948ea7f46bb980d7c52190

Byte copies (`cp`), none edited. Paths in the source column are relative to the old forge repo (`C:/QAFactory/forge-repo/` in the card).

| file | source path in forge-repo | source commit | sha256 |
|---|---|---|---|
| truth.yaml | experiments/mybooks/truth/add-to-cart.yaml | 07ac5f506c13d306b8948ea7f46bb980d7c52190 | d47f80031694b4f1ee9147476fbc6ca2de4c3a5be211ed3adb6edbff7164deb4 |
| story/LOCAL-1.md | experiments/mybooks/factory-vs-free-agent/story/LOCAL-1.md | 07ac5f506c13d306b8948ea7f46bb980d7c52190 | 7a7fde710e223b8ef1a717faa5158554adefc3fd6c5896c9e1ff1170cd3294cb |
| free-prompt.md | experiments/mybooks/factory-vs-free-agent/free-agent-prompt.md | 07ac5f506c13d306b8948ea7f46bb980d7c52190 | 10fec8de72d292df54bc7ecd814983f8881b7ac4569bd482c24df89e6fba9dbc |
| stand/stand.ps1 | experiments/mybooks/factory-vs-free-agent/stand/stand.ps1 | 07ac5f506c13d306b8948ea7f46bb980d7c52190 | 4708b1a976a142f3b4252b3413bc48dd505fc2f56e18dcd711c1082daaee34f5 |
| stand/free-mcp.json | experiments/mybooks/factory-vs-free-agent/stand/free-mcp.json | 07ac5f506c13d306b8948ea7f46bb980d7c52190 | d725c488edc8b0ec8ac076492d634dac95eb35af8d6bd8920a531333d66e3bf6 |
| history/lr2-1-judgment.yaml | experiments/mybooks/factory-vs-free-agent/judgment.yaml | 07ac5f506c13d306b8948ea7f46bb980d7c52190 | 9f0eb6fde12008cfb3c69ca4b2324c206a04fabdf0cc0bbd850f7619071378ca |
| answers/README.md | experiments/mybooks/factory-vs-free-agent/answers/README.md | 07ac5f506c13d306b8948ea7f46bb980d7c52190 | d0449f0215409eb3349420152d6b859ea8942d2bec63a9b3d1a7e443d7bee7ef |
| answers/no-decision-yet.md | experiments/mybooks/factory-vs-free-agent/answers/no-decision-yet.md | 07ac5f506c13d306b8948ea7f46bb980d7c52190 | 0ddf67ab701e54dbf121a2b8b70d15bb219eb22c4794d4ec77f199a85c9bbfd6 |
| answers/no-tracker.md | experiments/mybooks/factory-vs-free-agent/answers/no-tracker.md | 07ac5f506c13d306b8948ea7f46bb980d7c52190 | dcceab9201f3e0778cd73b73739192427df6d6e6a3cd68a5daeef62656fe73a6 |
| answers/cart-quantity-multidigit.md | experiments/mybooks/factory-vs-free-agent/answers/cart-quantity-multidigit.md | 07ac5f506c13d306b8948ea7f46bb980d7c52190 | 03ff2086ae3fe136e33c735f719b22e3bd48842090dc4c653379b5d2927253aa |
| answers/out-of-stock-disabled-button.md | experiments/mybooks/factory-vs-free-agent/answers/out-of-stock-disabled-button.md | 07ac5f506c13d306b8948ea7f46bb980d7c52190 | c69bd92ab84af43579fbbb9b2c627680e9364a442aa29ae5f0223d442dd91673 |
| answers/no-change-current-code.md | experiments/mybooks/factory-vs-free-agent/answers/no-change-current-code.md | 07ac5f506c13d306b8948ea7f46bb980d7c52190 | 8667f4186b2a22b7f469f9a79408dc5b16226155d8468793edbb34c750d982d1 |

not found: `task/XPANBFLFA-44.xml` (the exported ticket the story names): `find / -name 'XPANBFLFA*'` found no file; `grep -rl XPANBFLFA` over experiments/mybooks hits only text files that name it (LOCAL-1.md, RUN-INSTRUCTIONS.md, answers/no-tracker.md and others), no export. story/ holds LOCAL-1.md only.

Not carried by design (card C0-2 Left behind): old-flow answers (`gate-a-*`, `s2-*`..`s5-*`, `ticket-title-go-on`), `RUN-INSTRUCTIONS.md`, `notebook.md`, `factory-vs-free-agent.md`, `cart-1-run-problems.md`, `thinking-roles/`, `disputed-check-plain-agent/`, `runs/`. Thin pass (A27) items `seeds/`, `answers/tests-root.md` and the owner's story file are not part of this card's carried set (`tests-root.md` is absent from the clone: searched by name).
