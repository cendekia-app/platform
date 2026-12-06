# adapters

Integrations with outside systems, named after the system (`dapodik`, `xendit`, `whatsapp`, ...).

Modules never call an adapter directly. A module declares the port it needs in `internal/application/ports.go` and exports it from `contract.go` (for example `finance.PaymentGateway`); the adapter implements it, and `cmd/` wires the two together. That way a module can be tested without a network and a provider can be swapped without touching the module.

There are no adapters yet. The first one arrives with the feature that needs it.
