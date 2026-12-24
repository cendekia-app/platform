# 0021. Give family requests their own scope and database role

- Status: Proposed
- Date: 2026-12-24
- Deciders: Fariz

## Context

Staff requests carry a unit, and row-level security lets them read that unit. Permissions and relations then narrow the
rows in Go. Guardians will outnumber staff, work from private phones, and may see one or two children among hundreds.
If guardians were ordinary members, one forgotten filter in any module would show a parent another family's child.

## Decision

- A guardian is not a member of a unit. `access.membership` keeps staff and the board only.
- A family operation is registered in the scope `child` and takes `X-Child-ID`. The kernel asks access whether this
  account may see this child now, without a cache, and puts one unit, one child and one guardian in the scope.
- Staff operations need a membership, so a guardian's session cannot reach them. Family operations need a child, so a
  staff role cannot reach those.
- In a child scope, `db.InTenantBatch` and `db.ScopeTx` switch the transaction to the role `cendekia_family` and leave
  the unit settings empty. The role has no privilege until a module's migration grants a table or some of its columns
  together with a policy on `tenancy.family_child()`.

## Consequences

- A module that forgets a filter returns no rows or an error, never another child's rows.
- Every table a family reads needs a grant and a policy in a migration, which a reviewer can list with one search.
- Staff queries keep their plans: the new policies apply only to `cendekia_family`.
- A family request may need a fact about the school, such as its service hours or who leads a class. The module reads it
  through `tenancy.UnitOnly`, a read of the unit, and passes nothing about a child or a family through it.
- Code reached by family operations cannot reuse a staff query that joins ungranted tables.

## Alternatives considered

- A membership with the role `guardian`: reuses everything, and opens every unit-wide table to a missing filter.
- An extra condition on every staff policy: protects the same rows, but changes the plans of busy finance queries and
  still opens a new table by default.
- A separate family service with its own login: stronger, but a second deployment and a second copy of module wiring.
