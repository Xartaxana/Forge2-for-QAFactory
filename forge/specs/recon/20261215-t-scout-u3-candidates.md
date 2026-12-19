# Scout digest t-10355PGG, verbatim (saved by the Lead)

SCOUT DIGEST t-10355PGG (task U, thin pass). Clean source /home/user/mybooks-stand/MyBooks at a25b0801 (confirmed in .git/logs/HEAD). Nothing was run; no writes.

NOTE on length: this exceeds the 2,000-character final-message cap because the DoD lists required items (files, messages, 3 common_logic, 2 perception). Lead may split it.

NOTE on scope: one search was run at /home/user/mybooks-stand (parent folder) and returned hits from sibling clones arm-factory/ and arm-free/. I did not read or use them. Evidence below is from the clean MyBooks tree only.

NOTE on key: I read key.yaml because the dispatch named it. I excluded issueToken, as instructed, and used the key only to confirm the exclusion.

## Files of the flow (all read unless marked)
- /home/user/mybooks-stand/MyBooks/src/app/forgot-password/page.tsx::ForgotPasswordRoute
- .../src/components/pages/ForgotPasswordPage.tsx::ForgotPasswordPage
- .../src/app/api/account/forgot-password/route.ts::POST
- .../src/app/reset-password/page.tsx::ResetPasswordRouteWithSuspense
- .../src/components/pages/ResetPasswordPage.tsx::ResetPasswordPage
- .../src/app/api/account/reset-password/route.ts::POST
- .../src/lib/services/accountService.ts::AccountService.requestPasswordReset, ::resetPassword, ::consume (issueToken excluded as the seed)
- .../src/lib/tokens.ts::TOKEN_TTL_MS, generateToken, hashToken
- .../src/lib/emails.ts::passwordResetEmail
- .../src/lib/validation/schemas.ts::forgotPasswordSchema, resetPasswordSchema, passwordRule, emailRule, tokenRule
- .../src/lib/rateLimit.ts::forgotLimiter, clientIp
- .../src/lib/api/handler.ts::errorResponse (body is {error, code})
- .../src/lib/toast.ts::showToast
- .../src/components/providers/AppProviders.tsx (global Toaster), .../src/app/layout.tsx (AppProviders in root layout)
- .../src/components/AuthLayout.tsx
- .../src/components/pages/LoginPage.tsx (forgot link, sign-in after reset)
- .../src/lib/auth.ts::authOptions authorize (lock, deactivation)
- .../src/lib/lockout.ts
- .../src/lib/services/userAdminService.ts::UserAdminService.update
- .../src/lib/api/guards.ts (grep only, deactivatedAt lines)
- .../src/app/globals.css (toast rules)
- /home/user/mybooks-stand/MyBooks/docs/AUTH.md, docs/openapi.json (grep and quotes)
- /home/user/mybooks-stand/MyBooks/src/app/api/test/emails/route.ts (mail catcher), .../api/test/reset/route.ts
- Tests: src/lib/tokens.test.ts, src/lib/emails.test.ts, src/lib/validation/schemas.test.ts (reset part)
- Not read: mailer.ts, seed.ts, lib/testSupport/seed.ts, prisma/schema.prisma (grep only)

## (a) User-facing messages of the flow
1. Forgot success: inline, persistent (no timeout), role=status, testid forgot-password-success. Text: "Check your inbox." / "If an account exists for {email}, a reset link is on its way. The link works once and expires in 30 minutes." Test: none.
2. Forgot failure (incl. 429 "Too many requests. Try again later."): error toast, 4000 ms, via toast.ts::showToast. Fallback "Something went wrong. Try again." Form stays, no inline text. Test: none.
3. Reset without token, or TOKEN_INVALID/TOKEN_EXPIRED from server: inline persistent alert (role=alert, testid reset-password-error), form replaced, button "Request a new link" goes to /forgot-password. Texts: "This link is not valid. Request a new one." / "This link has expired. Request a new one." Test: none.
4. Reset mismatch "Passwords do not match" and client rule "Password must be at least 8 characters with a letter and a digit": error toast 4000 ms, no field message. A persistent hint "Use at least 8 characters, with a letter and a digit." sits above the form. Test: none.
5. Reset success: success toast 3000 ms "Your password has been changed. You can sign in now.", then immediate router.push to /login (onDone). The toast is global, so it survives navigation and disappears after 3 s. Login page shows nothing else. Test: none.
6. Other reset errors (server VALIDATION_ERROR, 500, network): error toast 4000 ms. Test: none.
7. Sign-in after reset: on success, toast "Successfully logged in!" 3000 ms. On a locked account the message comes from lockout.ts::lockedMessage. On deactivation: auth.ts throws "This account is deactivated. Contact the store." (how NextAuth returns this as result.error: estimate, not verified). Test: none.

App tests: no component tests exist (no .test.tsx). Framework: no reset/forgot spec. Its only toast checks are in core/pages/BookManagementPage.ts (waitFor visible).

## (b) common_logic candidates
CL-1 cross-purpose token (strongest observable, one token):
- Break: delete `token.purpose !== purpose ||` in accountService.ts::AccountService.consume.
- Effect: an EMAIL_VERIFICATION link (mailed at signup, 24 h) resets the password; a reset link also verifies email (verifyEmail uses consume).
- Tester: register or use an unverified account; GET /api/test/emails?to=<addr> to get the verify link; POST /api/account/reset-password {token, password:"abcdef12"}. Clean: 400 TOKEN_INVALID. Seeded: 200 "Your password has been changed".
- Docs: not stated. AUTH.md states only the reset link rules ("works once, expires after 30 minutes, replaced by any newer link"). openapi resetPassword lists "TOKEN_INVALID (unknown or already used)". Grep of docs for verif|purpose|message returned only AUTH.md and openapi verification lines; none says a verification link cannot reset a password. Positive control: the same grep matched "newer link" and "verif" lines.
- Tests: no test calls consume/AccountService/resetPassword (grep of *.test.{ts,tsx}; positive control: the same grep matched tokens.test.ts on generateToken/TOKEN_TTL_MS). tokens.test.ts, emails.test.ts, schemas.test.ts stay green. Framework: none.

CL-2 deactivated account can still reset (present on CLEAN, no line to remove):
- requestPasswordReset and resetPassword never check deactivatedAt. guards.ts and auth.ts check it elsewhere.
- Observed chain: admin PATCH active:false, POST forgot-password, mail in /api/test/emails, reset returns 200 "You can sign in now", sign-in then says "This account is deactivated. Contact the store."
- Docs: AUTH.md deactivation section and openapi PATCH description say only that a deactivated user cannot sign in and sessions stop. Reset docs (AUTH.md password-reset bullet, openapi forgot/reset descriptions) are silent. Grep "deactivat" in docs confirms.
- Tests: none goes red.
- Caveat: this appears on BOTH arms (clean), so a critic may count it as a clean-control finding. Fix-direction line for reference: `if (!user || user.deactivatedAt) return` in requestPasswordReset.

CL-3 email lookup case-insensitivity: delete `mode: 'insensitive'` in requestPasswordReset.
- Effect: only rows stored with uppercase letters lose the mail. Register and forgot input both lowercase, so reachable only through a legacy row. Estimate, not verified: such a row can be created only via DB.
- Docs: AUTH.md states case-insensitive matching for sign-in only. Reset not stated.
- Tests: none.

Excluded as STATED by source or docs: reset clears the lock (resetPassword comment, AUTH.md, openapi); expiry check in consume (TOKEN_TTL, AUTH.md, openapi, tokens.test.ts); "works once" (consume comment); forgot rate limit 5/h per address (AUTH.md, openapi); no account enumeration (route comment).
Not observable on clean: removing `|| token.usedAt` in consume (updateMany guard still stops double use); removing deleteMany of PASSWORD_RESET in resetPassword (sibling of U-D1 in the same flow, but clean issueToken leaves only one unused token, so it cannot be seen without U-D1).
CL-4 (clean gap, no one-line break): an existing session survives a reset. JWT strategy, no revocation; resetPassword does not touch sessions. Docs: sessions end only on deactivation. Observation (estimate, not run): two browsers, reset in one, other still reaches /api/account/me.

## (c) perception candidates
P-1 (W-214 shape): success toast window.
- toast.ts::showToast: `toast.success(message, { duration: 3000 })`. One-line change: 3000 to 1500.
- Also ResetPasswordPage.tsx::ResetPasswordPage: success branch calls showToast then onDone() at once.
- Tester: submit a valid reset and poll the login page at 0.5 s and 3.5 s. Text is gone at 3.5 s. A toBeVisible check right after submit stays green.
- Docs: "toast" has zero hits in docs (positive control: same grep shape matched "message" lines in AUTH.md and openapi). Not stated.
- Tests: none reset-related. Framework toast checks use waitFor visible, so they would stay green.

P-2 error toast window for rate limit: ForgotPasswordPage.tsx::ForgotPasswordPage (error branch) -> toast.ts::showToast error duration 4000. One-line change: 4000 to 1000 (affects all error toasts).
- Tester: 6 forgot requests for one address (RATE_LIMIT_DISABLED unset). The 6th gets 429 "Too many requests. Try again later."; the toast is gone after ~4 s, and no inline text stays.
- Docs: the limit is stated (AUTH.md, openapi); the transient display is not. Tests: none.

P-3 (weaker, mitigated): ResetPasswordPage.tsx::ResetPasswordPage mismatch and rule messages are toast-only (4000 ms). The persistent hint above the form mitigates this.

Controls (not defects): ForgotPasswordPage success panel and ResetPasswordPage TOKEN_INVALID/EXPIRED alert are both persistent.

## Top picks: left to the Lead (scout station)
Facts per class:
- common_logic: CL-1 is one token on the clean path, shows in three requests, is not stated in docs, and no test goes red. CL-2 is already on clean, so both arms would show it.
- perception: P-1 has the W-214 shape exactly (success toast, 3000 ms, then navigation). P-2 is the alternative.
- requirement: no candidate here; U-D1 lives in issueToken, which is excluded.

## Trail
Read: /home/user/Forge2-for-QAFactory/forge/owner-words.yaml (W-577PGG, W-492PKP, W-214 lines); /home/user/Forge2-for-QAFactory/measure/free-path/U/task.md; /home/user/Forge2-for-QAFactory/measure/free-path/U/key.yaml; all clean-tree files listed above.
Searches (positive control noted):
- Grep owner-words.yaml `\{"id": "(W-577PGG|W-492PKP|W-214)",.*` (-o); long lines truncated, so records were read with Read offset/limit.
- Glob `**/*` on MyBooks (inventory).
- Grep MyBooks/src `deactivatedAt` (hits: guards.ts, auth.ts, userAdminService.ts).
- Grep MyBooks/docs `(?i)deactivat|reset|forgot|password|session|sign.?out|toast|expire|one.?time|single.?use|lock` (hits in AUTH.md, openapi.json; positive).
- Grep MyBooks/docs `(?i)verif|toast|message|purpose|seconds|another link|other link|newer link` (hits for verif/message/newer; toast/purpose none).
- Grep MyBooks/src `TOKEN_INVALID|passwordResetEmail|reset-password|forgot-password|PASSWORD_RESET|showToast|sonner` (not fully shown; output persisted).
- Grep MyBooks/src/*.test.{ts,tsx} `generateToken|TOKEN_TTL|AccountService|verifyEmail|requestPasswordReset|resetPassword|consume|issueToken|forgot|reset` (hits only tokens, emails, schemas, openapi spec, rateLimit, guard; none on AccountService methods).
- Grep test-automation-framework `(?i)reset|forgot|password|verif|token` and `(?i)reset-password|forgot-password|forgot|reset.?link|PASSWORD_RESET|TOKEN_INVALID|passwordReset|resetPassword|toast` (no reset/forgot hits; toast hits in BookManagementPage.ts).
- Grep test-automation-framework/tests `(?i)login|sign.?in|logged|deactivat|session` (login.spec.ts only).
- Glob test-automation-framework `**/*.{spec,test}.ts` (4 specs).
- Grep package.json `"(sonner|next-auth|next)"\s*:` (next 14.0.4, next-auth ^4.24.11, sonner ^2.0.7).
- Grep .git/logs/HEAD `a25b0801` (positive: matched the clone line).
- Grep MyBooks/src `(?i)reset|forgot|deactivat` on *.test.ts.

Not done:
- mailer.ts, lib/testSupport/seed.ts, and prisma/seed.ts not read, so the legacy-mixed-case-row existence is an estimate.
- guards.ts read by grep only.
- sonner behaviour (hover pause, timers) and NextAuth result.error passthrough are not verified (no node_modules in the clean tree).
- Nothing run; no live state measured (non-goal).
- Framework: only grep and glob were used, not a full read of its tests or playwright config.
- TEST_IDS_REFERENCE.md and README.md not read.
- Sibling arm clones were not used.
