package http

import (
	"context"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// PupilName is a pupil of a class as the group screen lists them.
type PupilName struct {
	ID   value.ID `json:"id" format:"uuid" maxLength:"36"`
	Name string   `json:"name" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
}

type PupilGroupForm struct {
	ID         *value.ID  `json:"id,omitempty" format:"uuid" maxLength:"36" doc:"Of a group that exists. Absent for a new one."`
	Name       string     `json:"name" minLength:"1" maxLength:"40" pattern:"^[^\\x00-\\x1f]*$"`
	TeachingID value.ID   `json:"teachingId" format:"uuid" maxLength:"36" doc:"The class's subject the group is taught."`
	StaffID    value.ID   `json:"staffId" format:"uuid" maxLength:"36" doc:"The group's teacher."`
	StudentIDs []value.ID `json:"studentIds" format:"uuid" maxItems:"200" doc:"Pupils of the class."`
}

type DivisionForm struct {
	ID     *value.ID        `json:"id,omitempty" format:"uuid" maxLength:"36" doc:"Of a division that exists. Absent for a new one."`
	Name   string           `json:"name" minLength:"2" maxLength:"40" pattern:"^[^\\x00-\\x1f]*$" doc:"Such as religion or language level."`
	Groups []PupilGroupForm `json:"groups" minItems:"2" maxItems:"10"`
}

type PupilGroupsForm struct {
	SchoolYearID value.ID       `json:"schoolYearId" format:"uuid" maxLength:"36"`
	Divisions    []DivisionForm `json:"divisions" maxItems:"10" doc:"Every division of the class. One left out is removed."`
}

type PupilGroup struct {
	ID         value.ID   `json:"id" format:"uuid" maxLength:"36"`
	Name       string     `json:"name" maxLength:"40" pattern:"^[^\\x00-\\x1f]*$"`
	TeachingID value.ID   `json:"teachingId" format:"uuid" maxLength:"36"`
	StaffID    value.ID   `json:"staffId" format:"uuid" maxLength:"36"`
	StaffName  *string    `json:"staffName,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" doc:"Absent when the staff record is gone."`
	StudentIDs []value.ID `json:"studentIds" format:"uuid" maxItems:"200"`
}

type Division struct {
	ID      value.ID     `json:"id" format:"uuid" maxLength:"36"`
	Name    string       `json:"name" maxLength:"40" pattern:"^[^\\x00-\\x1f]*$"`
	Groups  []PupilGroup `json:"groups" maxItems:"10"`
	Without []value.ID   `json:"withoutStudentIds" format:"uuid" maxItems:"200" doc:"Pupils of the class in none of the groups."`
}

type PupilGroups struct {
	ClassGroupID value.ID    `json:"classGroupId" format:"uuid" maxLength:"36"`
	Pupils       []PupilName `json:"pupils" maxItems:"200" doc:"The class today, by name."`
	Divisions    []Division  `json:"divisions" maxItems:"10"`
	Version      int32       `json:"version" minimum:"0" maximum:"2147483647"`
}

type (
	getGroupsInput struct {
		ID           value.ID `path:"classGroupId" format:"uuid" maxLength:"36" doc:"Class ID."`
		SchoolYearID value.ID `query:"schoolYearId" required:"true" format:"uuid" maxLength:"36" doc:"School year ID."`
	}
	saveGroupsInput struct {
		ID value.ID `path:"classGroupId" format:"uuid" maxLength:"36" doc:"Class ID."`
		StartMatch
		Body PupilGroupsForm
	}
)

func (h Handler) groups(c app.Contracts) {
	app.Handle[getGroupsInput, result[PupilGroups]](c, "unit", "academic.pupil_group.read", huma.Operation{
		OperationID: "getPupilGroups", Method: "GET", Path: "/classes/{classGroupId}/groups", Summary: "Read the pupil groups of a class",
		Description: "The class's divisions, who is in each group and who is in none." + planned + ".",
	}, h.getGroups)
	app.Handle[saveGroupsInput, result[PupilGroups]](c, "unit", "academic.pupil_group.update", huma.Operation{
		OperationID: "savePupilGroups", Method: "PUT", Path: "/classes/{classGroupId}/groups", Summary: "Save the pupil groups of a class", RequestBody: body("Every division of the class."),
		Description: "A pupil is in at most one group of a division. A removed group leaves the timetable and keeps its journals." + planned + ", pupil-group-invalid, teaching-invalid, teacher-clash, version-conflict.", Errors: []int{409, 412, 428},
	}, h.saveGroups)
}

func (h Handler) getGroups(_ context.Context, _ *getGroupsInput) (*result[PupilGroups], error) {
	return nil, errNoDatabase
}

func (h Handler) saveGroups(_ context.Context, _ *saveGroupsInput) (*result[PupilGroups], error) {
	return nil, errNoDatabase
}
