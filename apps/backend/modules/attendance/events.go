package attendance

import "github.com/cendekia-app/platform/apps/backend/modules/attendance/internal/domain"

// RegisterSaved is emitted once per accepted daily revision, including corrections.
const RegisterSaved = domain.RegisterSaved

type RegisterSavedV1 = domain.RegisterSavedV1
