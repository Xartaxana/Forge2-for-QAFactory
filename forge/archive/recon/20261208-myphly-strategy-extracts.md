# Strategy extracts for the AI QA Factory team

> **Internal to the EPAM team. Draft, not agreed with TMNAS.** Do not forward this file to the customer.

## Why you are getting this

The Phase 2 test strategy for MyPHLY puts the AI QA Factory at the centre of testing. This file collects the passages of the draft that mention the Factory, plus the passages that define what it is expected to produce, so you can check how far the Factory matches our expectations.

## How to read it

- Everything in a quote block is copied word for word from the draft strategy (`phase-2-test-strategy-AI-draft.md`). Only the colour and review markers of the draft are removed. The section number is given above each quote. The two-column table in 5.4 is shown as two lists.
- The strategy is a draft. Some passages are proposals and some depend on answers from TMNAS (see part 6).
- Under each part, **Please assess** lists what we would like you to answer. Answer "yes", "partly" or "no", and add what is missing.

## 1. The role of the Factory

**Strategy 5.2 Writing test cases**

> * Test cases are written in Azure Test Plans from the story acceptance criteria. AI QA Factory created them based on user story. TMNAS test cases are used as a reference only when needed.
> * Each case maps to a story and an acceptance criterion; automated tests carry the same ID in their title.

**Strategy 5.3 Test execution and defect tracking**

> * **The AI QA Factory is the main way user stories are tested.** For each story the Factory writes the test cases from the story and its acceptance criteria, saves them in Azure Test Plans and executes them against the test environment.
> * **The Factory also executes the cases that would be run by hand.** It drives a real browser through Playwright MCP, follows the steps, checks the expected results and attaches evidence (steps, screenshots, traces) to the test run.
> * **People test manually only by exploration.** They also review the Factory results and check that the cases cover the acceptance criteria. They decide whether a failure is a product defect, a test problem or an environment problem.
> * Fixes arrive in a new build. The Factory re-runs the failed cases and QA verifies the fix. The defect is closed if it cannot be reproduced and does not affect related components. If it persists, it is reopened. A different problem found during verification gets a new ticket.

**Strategy 6.3 Test methods**

> * Testing user stories with the AI QA Factory is considered the primary method of testing the application.
> * Manual exploratory and integration testing provides quality oversight for the testing performed by the AI QA Factory.

**Strategy 6.2 Functional test levels**

> | **Level** | **Purpose and content** | **Execution** |
> | --- | --- | --- |
> | Critical path | Flows with the highest business impact and risk: registration and JIT login, role-based access, bill-pay entry, claims, reports, binding, agency user administration, impersonation. | Executed by the AI QA Factory; stable cases are automated as regression tests. Exploratory testing by people. |
> | Extended | Boundary values, invalid data, rare scenarios, error and timeout handling. | Some scenarios are checked during exploratory testing. |

**Please assess**

- Can the Factory write the test cases from a user story and its acceptance criteria and save them in Azure Test Plans, with each case linked to the story and the criterion?
- Can it execute the cases against the test environment and attach evidence (steps, screenshots, traces) to the test run?
- Can it re-run failed cases after a fix?
- Can it cover the critical-path flows listed in 6.2 with its own execution?

## 2. Use of AI and the boundary with people

**Strategy 5.4 Use of AI in testing**

> SOW section 3.2 allows GenAI tooling (GitHub Copilot Enterprise in Agent mode, GPT and Claude models) across the lifecycle, including test design, execution, analysis and reporting, with humans at the review boundaries. The AI QA Factory is a set of skills and agents that run in GitHub Copilot Agent mode, so it uses the tooling the SOW provides.
>
> **AI-assisted**
>
> • Writing test cases from stories, designs and acceptance criteria  
> • Executing the cases, including those that would be run by hand, through Playwright MCP, with evidence  
> • Generating Playwright and TypeScript tests and page objects following the framework agent instructions  
> • Re-running failed cases after fixes  
> • Analyzing failures, grouping duplicates and drafting defect text  
> • Drafting status and test execution reports  
>
> **Stays a human activity (SOW 3.2)**
>
> • Manual exploratory testing as oversight of the Factory work  
> • Reviewing and approving generated cases and test code  
> • Deciding whether a failure is a product defect, a test problem or an environment problem  
> • Unit tests (development team)  
> • Story verification by BA and PO  
> • User acceptance testing (TMNAS)  
>
> The SOW lists the models (GPT and Claude). Whether the Factory agents may use Playwright MCP or CLI inside Copilot there is still to be confirmed [Q7].

**Please assess**

- Does the Factory do everything in the AI-assisted column today? Which items are missing or only partly done?
- Is the split of review and decisions in the second column the way the Factory is meant to work?
- Which of the Factory's tools need approval on the TMNAS environment (Playwright MCP, CLI, the ADO MCP server)?

## 3. Generated tests and the automation framework

**Strategy 5.3 Test execution and defect tracking**

> * **Stable cases are automated.** The Factory turns the cases it has executed into Playwright and TypeScript tests in the project framework, following the framework agent instructions.

**Strategy 8.1 Decision**

> Phase 2 reuses the **Playwright and TypeScript** framework delivered in Phase 1. SOW section 2.3 names it as a TMNAS-preferred tool, and discussions in discovery recorded it as a customer requirement. Reasons: about 414 verified tests to keep alive; one stack with the React and Next.js front end; static typing catches invalid locators and contract changes at compile time; API and database checks can live in the same runner.

**Strategy 8.2 Where things live**

> | **Need** | **Approach** |
> | --- | --- |
> | Private area UI tests | New folders next to the existing ones: private-area page objects and components, tests grouped by business area, access matrix, identity, reports, admin, parity. Prefer getByRole, getByLabel and data-testid over CSS fragments. |
> | Roles | A setup project signs in once per role and saves a storage state per role. Credentials come from environment variables or pipeline secrets. |
> | API tests | A separate project using the Playwright request context, with a typed client and a token fixture per role. Folders: schema, rbac, identity, one per domain API, reporting. |
> | Tags | Existing tags (@smoke, @prodReady, @formSubmit, @redirect, @VDI, @mobile, @tablet, @desktop) plus @myphly, @rbac, @parity, @api. |
> | Rules for authors and AI agents | The framework instructions: add, do not rename; types and lint must pass; no assertions inside page objects. |

**Strategy 8.3 Automation rules**

> * Automate what is stable and repeated: smoke, access matrix, API contracts, critical journeys, component visuals. Keep exploratory, UAT-style and screen-reader checks manual.
> * Cases that the AI QA Factory has executed and that prove stable are automated as Playwright and TypeScript tests during story testing, and a person reviews the code. Each test maps to an ADO test case and an acceptance criterion.

**Please assess**

- Does the Factory turn executed cases into Playwright and TypeScript tests in our framework, with page objects, following the framework agent instructions?
- Does it follow the rules in the last row of the 8.2 table (add, do not rename; types and lint must pass; no assertions inside page objects)?
- Can the generated tests be tied to an ADO test case and an acceptance criterion by ID, and use the role set-up, tags and API client described in 8.2?
- How does a person review the generated code today?

## 4. What we expect the Factory to cover

**Strategy 7.1 Functional testing and legacy parity**

> | **Item** | **Description** |
> | --- | --- |
> | Objective | Validate that migrated pages and capabilities behave like legacy and meets the story and design requirements: navigation, forms, validation messages, search, downloads, account actions. |
> | Technique | Run the legacy flow and the new flow with the same data and role and compare outcomes and business rules. Valid and invalid data; appropriate error messages. Test components together with the page elements where they live. |
> | Existing tests | The Phase 1 tests do not cover the private pages or sign-in, so they cannot show parity by themselves. We write the private-area end-to-end tests. |

**Strategy 7.2 Role-based access testing (RBAC)**

> A central risk. The agent menu is much larger than the insured menu, and Agency Admin and Admin add more.
> * **How we test them (proposal, to agree).** The matrix is built by group of roles, not by 29 separate roles: one representative per group, plus the roles that change what a page shows or allows. Hide flags are tested on and off, in the UI and in the API (the API must enforce it, not only the UI). Staff roles must be refused as impersonation targets. B.U.S. roles are used outside MyPHLY, so we check only what they see in MyPHLY. The final role model (Entra roles or data in PhlyDB, options still open) decides how many test users we need.
> * **UI:** menu items and actions per role.
> * **Direct URL:** a role without access gets the expected denial, not the page.
> * **API:** endpoints by group of roles: allowed, 401 without token, 403 for a wrong role, and no data of other agencies.
> * **Data scoping:** users only see data they are entitled to (own policies, own agency, producer group override).
> * **Server-side rendering:** the first server response contains only role-correct content; sensitive logic stays on the server and no protected data reaches the browser through client-only calls.

**Strategy 7.8 Regression testing**

> * **New Phase 2 suites** (section 8): authentication and role access, private pages by business area, API schema and authorization, reports flow, impersonation and admin.
> * **Regression cases are defined in ADO**
> * **Cadence:** smoke after every deployment; targeted regression for the area changed by each story; full regression in the E2E phase and on each release candidate.

**Strategy 7.9 End-to-end testing**

> * Critical journeys per role across the integrated IDP and MyPHLY: register, sign in, find a policy, report a claim, request an endorsement, run and download a report, manage agency users, impersonate, sign out.
> * Validation of the chain: Contentful or database content, APIs and services, page rendering, for pages that depend on it.
> * Cutover journeys: sign-in with a legacy-origin account and a new Entra account on the same environment.
> * Bill pay: the handoff to the Payments Portal and back, checked by status or redirect result.

**Please assess**

- Can the Factory run a flow on the legacy portal and on the rebuilt page with the same role and data and compare the outcome?
- Can it work per role (sign in once per role, keep the session) and check what each role sees and is refused?
- Can it check an API response status and body by role, and check that the first server response holds no data the role must not see?
- Which of the flows in 7.9 can it run end to end today?

## 5. What the Factory needs from the project

**Strategy 4 Entry Criteria**

> * The scope register for the sprint is agreed: pages and capabilities from SOW Appendix 2 (in scope = Yes) and the shared components from Appendix 1.
> * Acceptance criteria are defined and the story meets the Definition of Ready agreed for Phase 2.
> * Designs are available and accepted for components that are redesigned.
> * API contracts are available for each domain API under test, and the list of fields (roles, user id, agency) that the identity token carries to the BFF is agreed.
> * Test scenarios and scripts are designed; test data is defined and prepared.
> * A dedicated test environment covering all in-scope systems (IdP, LDAP, SQL, SSO applications) is available (SOW section 7).
> * Test users exist for the groups of roles and agency setups we test, in the environment, with passwords stored in secrets only.
> * Integrations are configured on the test environment; third-party test endpoints or stubs are available.

**Please assess**

- What does the Factory need as input for a story (acceptance criteria, designs, the legacy page, the list of roles)?
- What access does it need (test environment, VPN, test users, ADO, Playwright MCP) and what is missing today?

## 6. Risks and open questions about the Factory

**Strategy 9 Risks (header row and rows 9 and 11)**

> | **#** | **Risk** | **Prob.** | **Impact** | **Mitigation** |
> | --- | --- | --- | --- | --- |
> | 9 | Restricted AI tooling on TMNAS environment | High | Slower test design and automation than the plan assumes. Our plan to limit manual QA depends on it. TMNAS refused AI tools in Phase 1 and may switch them off. | Confirm allowed tools and models early; settle Q7 (Playwright MCP in Copilot) before Sprint 1; keep human-only fallback with the manual estimate and the extra-QA decision (risk 11) |
> | 11 | The QA team is smaller than the AI-based estimate: two QAs for modernization and one for IdP (to recheck). Today: one QA, a second QA if raised to 100%, and the Phase 1 QA lead at about 25% for about 4 weeks. Phase 1 had four QAs | High | Integrations and user flows are not covered in time; one QA alone cannot cover all the integrations | Compare the team with the AI estimate once the Phase 1 QA lead shares it; decide on an extra QA on 26 Nov; keep a risk bucket |

**Strategy 10 Open Questions (header row and Q7)**

> | **#** | **Question** | **Section** | **Page ID** |
> | --- | --- | --- | --- |
> | Q7 | May the AI QA Factory agents use Playwright MCP or CLI inside GitHub Copilot on the TMNAS environment? The SOW (sections 3.2 and 7) provides Copilot Agent mode and an ADO MCP server; Playwright MCP is not mentioned. | 5.3, 5.4 | To add |

**Please assess**

- If TMNAS allows only the tools listed in the SOW, what does the Factory lose and what is the fallback?
- Do the estimates behind our plan to limit manual QA (risk 9 and risk 11) hold for the Factory as it is?

## Overall

1. Where does the Factory match these expectations today?
2. Where does it fall short, and what would it take to close the gap?
3. Is anything in the strategy more than the Factory can promise?
