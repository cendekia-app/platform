package http

import (
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

type GateDevice struct {
	ID      value.ID   `json:"id" format:"uuid" maxLength:"36"`
	Label   string     `json:"label" minLength:"1" maxLength:"60" pattern:"^[^\\x00-\\x1f]*$"`
	Kind    string     `json:"kind" enum:"kiosk,machine" maxLength:"7"`
	State   string     `json:"state" enum:"waiting,expired,active,revoked" maxLength:"7"`
	Last    *time.Time `json:"lastContact,omitempty" format:"date-time" maxLength:"40"`
	Version int32      `json:"version" minimum:"1" maximum:"2147483647"`
}

type GateSettings struct {
	Late  string `json:"lateAfter" maxLength:"5" pattern:"^(([01][0-9]|2[0-3]):[0-5][0-9])?$"`
	Share bool   `json:"shareWithFamily"`
}
type GatePolicy struct {
	GateSettings
	Version int32 `json:"version" minimum:"0" maximum:"2147483647"`
}
type SchoolGate struct {
	Devices []GateDevice `json:"devices" maxItems:"200" nullable:"false"`
	Policy  GatePolicy   `json:"policy"`
}
type GateArrival struct {
	Day   value.Date `json:"day" format:"date" maxLength:"10"`
	Local string     `json:"localTime" pattern:"^[0-2][0-9][.][0-5][0-9] (WIB|WITA|WIT)$" maxLength:"10"`
	Late  bool       `json:"late"`
}
type GateFeedback struct {
	Name    string       `json:"firstName,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]+$"`
	Class   string       `json:"className,omitempty" maxLength:"50" pattern:"^[^\\x00-\\x1f]+$"`
	Arrival *GateArrival `json:"arrival,omitempty"`
}
type GateConfirmation struct {
	Saved bool `json:"saved"`
}
type NewGateDevice struct {
	Label  string `json:"label" minLength:"1" maxLength:"60" pattern:"^[^\\x00-\\x1f]+$"`
	Kind   string `json:"kind" enum:"kiosk,machine" maxLength:"7"`
	Cloud  string `json:"cloudId,omitempty" maxLength:"64" pattern:"^[a-zA-Z0-9_-]*$"`
	Secret string `json:"secret" minLength:"16" maxLength:"64" pattern:"^[a-f0-9]+$"`
}
type GatePairing struct {
	Code  string `json:"code" minLength:"16" maxLength:"16" pattern:"^[a-f0-9]+$"`
	Token string `json:"token" minLength:"64" maxLength:"64" pattern:"^[a-f0-9]+$"`
}
type GateTap struct {
	Code string `json:"code" maxLength:"26" pattern:"^([0-9]{10}|[A-Z2-7]{26})$"`
	Age  int32  `json:"ageSeconds" minimum:"0" maximum:"86400"`
}
type GateChip struct {
	Card value.ID `json:"cardId" format:"uuid" maxLength:"36"`
	Chip string   `json:"chip" pattern:"^[0-9]{10}$" maxLength:"10"`
}
type deviceInput struct {
	Key
	Body NewGateDevice
}
type GateVersion struct {
	Match string `header:"If-Match" required:"true" pattern:"^\"[0-9]{1,10}\"$" maxLength:"12" doc:"Quoted current version."`
}

func (v *GateVersion) Resolve(_ huma.Context) []error {
	if v.Match == "" {
		return []error{huma.Error428PreconditionRequired("Versi data diperlukan")}
	}
	return nil
}

type revokeInput struct {
	GateVersion
	ID value.ID `path:"deviceId" format:"uuid" maxLength:"36" doc:"Gate device ID."`
}
type policyInput struct {
	GateVersion
	Body GateSettings
}
type chipInput struct {
	Key
	Body GateChip
}
type pairInput struct{ Body GatePairing }
type tapInput struct {
	Key
	Token string `header:"X-Gate-Token" required:"true" minLength:"64" maxLength:"64" pattern:"^[a-f0-9]+$" doc:"Paired device token."`
	Body  GateTap
}
type machineInput struct {
	Secret  string `query:"secret" hidden:"true"`
	RawBody []byte `contentType:"application/json"`
}

func (GateDevice) SchemaDescription() string   { return "One reader without its credential." }
func (GateSettings) SchemaDescription() string { return "Local cut-off and family visibility." }
func (GatePolicy) SchemaDescription() string   { return "Gate settings and their revision." }
func (SchoolGate) SchemaDescription() string   { return "The school's readers and policy." }
func (GateArrival) SchemaDescription() string  { return "A suggestion for the dated register." }
func (GateFeedback) SchemaDescription() string {
	return "Brief kiosk feedback, empty for an unreadable card."
}
func (GateConfirmation) SchemaDescription() string { return "Confirmation without any credential." }
func (NewGateDevice) SchemaDescription() string    { return "A reader with a fresh random secret." }
func (GatePairing) SchemaDescription() string {
	return "One-time code and a separate random kiosk token."
}
func (GateTap) SchemaDescription() string { return "A scan with its age at upload." }
func (GateChip) SchemaDescription() string {
	return "A student card and a keyboard reader's ten digits."
}

func (h Handler) gateContracts(c app.Contracts) {
	const manage = "attendance.device.manage"
	const connect = "attendance.device.connect"
	public := map[string]any{app.Public: true}
	app.Stub[struct{}, Result[SchoolGate]](c, "unit", "attendance.device.read", huma.Operation{OperationID: "getSchoolGate", Method: "GET", Path: "/gate", Summary: "Lihat perangkat gerbang", Description: "List the school's readers and current policy. Problems: gate-off."})
	app.Stub[deviceInput, Result[GateDevice]](c, "unit", manage, huma.Operation{OperationID: "createGateDevice", Method: "POST", Path: "/devices", Summary: "Tambah perangkat gerbang", Description: "Register a kiosk code or machine callback. Problems: gate-off, gate-conflict, idempotency-key-reused.", DefaultStatus: 201, Errors: []int{409}, RequestBody: &huma.RequestBody{Description: "Device and fresh secret."}})
	app.Stub[revokeInput, Result[GateDevice]](c, "unit", manage, huma.Operation{OperationID: "revokeGateDevice", Method: "POST", Path: "/devices/{deviceId}/revoke", Summary: "Putuskan perangkat gerbang", Description: "Permanently disable one reader. Problems: gate-missing, gate-off, version-conflict.", Errors: []int{412, 428}})
	app.Stub[policyInput, Result[GatePolicy]](c, "unit", manage, huma.Operation{OperationID: "updateGatePolicy", Method: "PATCH", Path: "/gate", Summary: "Atur jam masuk", Description: "Change the local cut-off and guardian access. Problems: gate-conflict, gate-off, version-conflict.", Errors: []int{409, 412, 428}, RequestBody: &huma.RequestBody{Description: "School gate policy."}})
	app.Stub[chipInput, Result[GateConfirmation]](c, "unit", manage, huma.Operation{OperationID: "linkGateChip", Method: "POST", Path: "/chips", Summary: "Daftarkan cip kartu", Description: "Bind a chip to an active pupil card. Problems: gate-off, gate-conflict, idempotency-key-reused.", Errors: []int{409}, RequestBody: &huma.RequestBody{Description: "Card and chip."}})
	app.Stub[pairInput, Result[GateConfirmation]](c, "global", connect, huma.Operation{OperationID: "pairGateKiosk", Method: "POST", Path: "/kiosk/pair", Summary: "Hubungkan perangkat gerbang", Description: "Exchange a code once. Problems: gate-denied.", Metadata: public, RequestBody: &huma.RequestBody{Description: "Pairing credentials."}})
	app.Stub[tapInput, Result[GateFeedback]](c, "global", connect, huma.Operation{OperationID: "recordGateTap", Method: "POST", Path: "/kiosk/taps", Summary: "Catat kedatangan", Description: "Record an arrival from a paired reader. Problems: gate-denied, idempotency-key-reused.", Metadata: public, RequestBody: &huma.RequestBody{Description: "A queued or live scan."}})
	app.Stub[machineInput, struct{}](c, "global", connect, huma.Operation{OperationID: "receiveGateScan", Method: "POST", Path: "/machine", Summary: "Terima pemindaian kartu", Description: "Acknowledge machine callbacks uniformly.", Metadata: public, DefaultStatus: 200, MaxBodyBytes: 8192, SkipValidateBody: true, RequestBody: &huma.RequestBody{Description: "Machine scan."}})

	if c.Global != nil {
		for _, item := range c.Global.OpenAPI().Paths {
			if item.Post != nil && item.Post.OperationID == "receiveGateScan" {
				for _, media := range item.Post.RequestBody.Content {
					media.Schema.MaxLength = new(8192)
				}
			}
		}
	}
}
