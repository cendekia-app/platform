package http

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/server"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/attendance/internal/domain"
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
type pairInput struct {
	Code string `header:"X-Gate-Credential" required:"true" minLength:"16" maxLength:"16" pattern:"^[a-f0-9]+$" doc:"One-time code shown to the office."`
	Body GatePairing
}
type tapInput struct {
	Key
	Token string `header:"X-Gate-Credential" required:"true" minLength:"64" maxLength:"64" pattern:"^[a-f0-9]+$" doc:"Token of the paired kiosk."`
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
	return "A fresh random token that the kiosk keeps."
}
func (GateTap) SchemaDescription() string { return "A scan with its age at upload." }
func (GateChip) SchemaDescription() string {
	return "A student card and a keyboard reader's ten digits."
}

func (h Handler) gateContracts(c app.Contracts) {
	const manage = "attendance.device.manage"
	const connect = "attendance.device.connect"
	public := map[string]any{app.Public: true}
	bearer := []map[string][]string{{"gateCredential": {}}}
	machine := []map[string][]string{{"gateMachine": {}}}
	app.Handle[struct{}, Result[SchoolGate]](c, "unit", "attendance.device.read", huma.Operation{OperationID: "getSchoolGate", Method: "GET", Path: "/gate", Summary: "Lihat perangkat gerbang", Description: "List the school's readers and current policy. Problems: gate-off."}, h.gateDesk)
	app.Handle[deviceInput, Result[GateDevice]](c, "unit", manage, huma.Operation{OperationID: "createGateDevice", Method: "POST", Path: "/devices", Summary: "Tambah perangkat gerbang", Description: "Register a kiosk code or machine callback. Problems: gate-off, gate-conflict, idempotency-key-reused.", DefaultStatus: 201, Errors: []int{409}, RequestBody: &huma.RequestBody{Description: "Device and fresh secret."}}, h.addDevice)
	app.Handle[revokeInput, Result[GateDevice]](c, "unit", manage, huma.Operation{OperationID: "revokeGateDevice", Method: "POST", Path: "/devices/{deviceId}/revoke", Summary: "Putuskan perangkat gerbang", Description: "Permanently disable one reader. Problems: gate-missing, gate-off, version-conflict.", Errors: []int{412, 428}}, h.revokeDevice)
	app.Handle[policyInput, Result[GatePolicy]](c, "unit", manage, huma.Operation{OperationID: "updateGatePolicy", Method: "PATCH", Path: "/gate", Summary: "Atur jam masuk", Description: "Change the local cut-off and guardian access. Problems: gate-conflict, gate-off, version-conflict.", Errors: []int{409, 412, 428}, RequestBody: &huma.RequestBody{Description: "School gate policy."}}, h.setGate)
	app.Handle[chipInput, Result[GateConfirmation]](c, "unit", manage, huma.Operation{OperationID: "linkGateChip", Method: "POST", Path: "/chips", Summary: "Daftarkan cip kartu", Description: "Bind a chip to an active pupil card. Problems: gate-off, gate-conflict, idempotency-key-reused.", Errors: []int{409}, RequestBody: &huma.RequestBody{Description: "Card and chip."}}, h.linkChip)
	app.Handle[pairInput, Result[GateConfirmation]](c, "global", connect, huma.Operation{OperationID: "pairGateKiosk", Method: "POST", Path: "/kiosk/pair", Summary: "Hubungkan perangkat gerbang", Description: "Exchange a code once. Problems: gate-denied.", Metadata: public, Security: bearer, RequestBody: &huma.RequestBody{Description: "Pairing credentials."}}, h.pairKiosk)
	app.Handle[tapInput, Result[GateFeedback]](c, "global", connect, huma.Operation{OperationID: "recordGateTap", Method: "POST", Path: "/kiosk/taps", Summary: "Catat kedatangan", Description: "Record an arrival from a paired reader. Problems: gate-denied, idempotency-key-reused.", Metadata: public, Security: bearer, RequestBody: &huma.RequestBody{Description: "A queued or live scan."}}, h.tap)
	app.Handle[machineInput, struct{}](c, "global", connect, huma.Operation{OperationID: "receiveGateScan", Method: "POST", Path: "/machine", Summary: "Terima pemindaian kartu", Description: "Acknowledge machine callbacks uniformly.", Metadata: public, Security: machine, DefaultStatus: 200, MaxBodyBytes: 8192, SkipValidateBody: true, RequestBody: &huma.RequestBody{Description: "Machine scan."}}, h.machine)

	if c.Global != nil {
		doc := c.Global.OpenAPI()
		if doc.Components.SecuritySchemes == nil {
			doc.Components.SecuritySchemes = map[string]*huma.SecurityScheme{}
		}
		doc.Components.SecuritySchemes["gateCredential"] = &huma.SecurityScheme{Type: "apiKey", In: "header", Name: "X-Gate-Credential", Description: "The one-time code of a kiosk, then its own token."}
		doc.Components.SecuritySchemes["gateMachine"] = &huma.SecurityScheme{Type: "apiKey", In: "query", Name: "secret", Description: "The secret in the callback address of a machine, which cannot send a header."}
		for _, item := range doc.Paths {
			if item.Post != nil && item.Post.OperationID == "receiveGateScan" {
				// Huma documents a raw body as a file.
				item.Post.RequestBody.Content["application/json"].Schema = &huma.Schema{Type: "object", AdditionalProperties: false, Description: "The event of the machine, read only after its secret is checked."}
			}
		}
	}
}

func arrivalView(a domain.Arrival) *GateArrival {
	if a.Local == "" {
		return nil
	}
	return &GateArrival{Day: a.Day, Local: a.Local, Late: a.Late}
}
func policyView(p domain.GatePolicy) GatePolicy {
	return GatePolicy{GateSettings: GateSettings{Late: p.Late, Share: p.Share}, Version: p.Version}
}
func deviceView(d domain.Device, now time.Time) GateDevice {
	return GateDevice{ID: d.ID, Label: d.Label, Kind: d.Kind, State: d.State(now), Last: d.Last, Version: d.Version}
}
func (h Handler) gateDesk(ctx context.Context, _ *struct{}) (*Result[SchoolGate], error) {
	if err := h.gate.Open(ctx); err != nil {
		return nil, problem(err)
	}
	devices, p, err := h.gate.Store.Desk(ctx)
	if err != nil {
		return nil, problem(err)
	}
	out := private(SchoolGate{Devices: make([]GateDevice, len(devices)), Policy: policyView(p)})
	now := h.gate.Clock.Now()
	for i, d := range devices {
		out.Body.Devices[i] = deviceView(d, now)
	}
	return &out, nil
}
func (h Handler) addDevice(ctx context.Context, in *deviceInput) (*Result[GateDevice], error) {
	if err := h.gate.Open(ctx); err != nil {
		return nil, problem(err)
	}
	b := in.Body
	d, _, err := h.gate.Add(ctx, b.Label, b.Kind, b.Cloud, b.Secret, in.Key.Key)
	if err != nil {
		return nil, problem(err)
	}
	out := private(deviceView(d, h.gate.Clock.Now()))
	return &out, nil
}
func (h Handler) gateVersion(ctx context.Context, match string) (int32, error) {
	if err := h.gate.Open(ctx); err != nil {
		return 0, problem(err)
	}
	v, err := strconv.ParseInt(strings.Trim(match, "\""), 10, 32)
	if err != nil {
		return 0, problem(domain.ErrGateConflict)
	}
	return int32(v), nil
}
func gateChange(err error) error {
	if errors.Is(err, domain.ErrVersion) {
		return fault(412, "version-conflict", "Data gerbang sudah berubah. Muat ulang halaman.")
	}
	return problem(err)
}
func (h Handler) revokeDevice(ctx context.Context, in *revokeInput) (*Result[GateDevice], error) {
	version, err := h.gateVersion(ctx, in.Match)
	if err != nil {
		return nil, err
	}
	now := h.gate.Clock.Now()
	d, err := h.gate.Store.Revoke(ctx, in.ID, version, now)
	if err != nil {
		return nil, gateChange(err)
	}
	out := private(deviceView(d, now))
	return &out, nil
}
func (h Handler) setGate(ctx context.Context, in *policyInput) (*Result[GatePolicy], error) {
	version, err := h.gateVersion(ctx, in.Match)
	if err != nil {
		return nil, err
	}
	p, err := h.gate.Store.SetPolicy(ctx, domain.GatePolicy{Late: in.Body.Late, Share: in.Body.Share, Version: version})
	if err != nil {
		return nil, gateChange(err)
	}
	out := private(policyView(p))
	return &out, nil
}
func (h Handler) linkChip(ctx context.Context, in *chipInput) (*Result[GateConfirmation], error) {
	if err := h.gate.Open(ctx); err != nil {
		return nil, problem(err)
	}
	if _, err := h.gate.School.Link(ctx, in.Body.Card, in.Body.Chip, in.Key.Key); err != nil {
		return nil, problem(err)
	}
	out := private(GateConfirmation{Saved: true})
	return &out, nil
}

func (h Handler) throttle(ctx context.Context, l *server.RollingLimit) error {
	if h.gate == nil {
		return errNoDatabase
	}
	if l.Take(h.gate.Clock.Now(), server.PeerKey(server.ClientIP(ctx).String())) > 0 {
		return fault(429, "rate-limit", "Tunggu sebentar, lalu coba lagi")
	}
	return nil
}
func (h Handler) pairKiosk(ctx context.Context, in *pairInput) (*Result[GateConfirmation], error) {
	if err := h.throttle(ctx, h.pairing); err != nil {
		return nil, err
	}
	if err := h.gate.Pair(ctx, in.Code, in.Body.Token); err != nil {
		return nil, problem(err)
	}
	out := private(GateConfirmation{Saved: true})
	return &out, nil
}
func (h Handler) tap(ctx context.Context, in *tapInput) (*Result[GateFeedback], error) {
	if err := h.throttle(ctx, h.scans); err != nil {
		return nil, err
	}
	f, err := h.gate.Tap(ctx, in.Token, in.Body.Code, in.Key.Key, in.Body.Age)
	if err != nil && !errors.Is(err, domain.ErrUnreadable) {
		return nil, problem(err)
	}
	out := private(GateFeedback{})
	if f.Arrival != nil {
		out.Body = GateFeedback{Name: f.FirstName, Class: f.ClassName, Arrival: arrivalView(*f.Arrival)}
	}
	return &out, nil
}
func (h Handler) machine(ctx context.Context, in *machineInput) (*struct{}, error) {
	if h.throttle(ctx, h.scans) == nil {
		// Never expose credential validity, card status or machine payloads in the response.
		_ = h.gate.Machine(ctx, in.Secret, in.RawBody)
	}
	return &struct{}{}, nil
}
