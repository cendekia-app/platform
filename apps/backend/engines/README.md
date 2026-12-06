# engines

Business engines shared by many modules. An engine is a library: no endpoints and no schema of its own. Its tables live in the schema of each module that uses it.

| Engine      | Status  | Used by                                                             |
| ----------- | ------- | ------------------------------------------------------------------- |
| `ledger`    | Done    | `finance`, `canteen`, `allowance`, `coop`, `accounting`, `donation` |
| `form`      | Planned | `admission`, `office`, `affairs`, `settings`                        |
| `workflow`  | Planned | `task`, `office`, `purchase`, `hr`                                  |
| `schedule`  | Planned | `academic`, `exam`, `transport`                                     |
| `numbering` | Planned | `office`, `finance`, `document`                                     |
| `rule`      | Planned | Every module that reads rule tables from `regulation`               |

`engines/` must not import `modules/` or `adapters/` (checked by `depguard`).
