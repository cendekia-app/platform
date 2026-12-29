package http

import (
	"context"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/academic/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/academic/internal/domain"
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
	StudentIDs []value.ID `json:"studentIds" format:"uuid" maxLength:"36" maxItems:"200" doc:"Pupils of the class."`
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
	StudentIDs []value.ID `json:"studentIds" format:"uuid" maxLength:"36" maxItems:"200"`
}

type Division struct {
	ID      value.ID     `json:"id" format:"uuid" maxLength:"36"`
	Name    string       `json:"name" maxLength:"40" pattern:"^[^\\x00-\\x1f]*$"`
	Groups  []PupilGroup `json:"groups" maxItems:"10"`
	Without []value.ID   `json:"withoutStudentIds" format:"uuid" maxLength:"36" maxItems:"200" doc:"Pupils of the class in none of the groups."`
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

func (h Handler) getGroups(ctx context.Context, in *getGroupsInput) (*result[PupilGroups], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	g, err := h.service.Groups(ctx, in.SchoolYearID, in.ID)
	if err != nil {
		return nil, problem(err)
	}
	return h.groupsBody(ctx, g)
}

func (h Handler) saveGroups(ctx context.Context, in *saveGroupsInput) (*result[PupilGroups], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	divisions := make([]domain.Division, len(in.Body.Divisions))
	for i, v := range in.Body.Divisions {
		divisions[i] = domain.Division{Name: v.Name, Groups: make([]domain.Group, len(v.Groups))}
		if v.ID != nil {
			divisions[i].ID = *v.ID
		}
		for n, x := range v.Groups {
			divisions[i].Groups[n] = domain.Group{Name: x.Name, Teaching: x.TeachingID, Staff: x.StaffID, Pupils: x.StudentIDs}
			if x.ID != nil {
				divisions[i].Groups[n].ID = *x.ID
			}
		}
	}
	g, err := h.service.SaveGroups(ctx, in.Body.SchoolYearID, in.ID, version(in.Match), divisions)
	if err != nil {
		return nil, problem(err)
	}
	return h.groupsBody(ctx, g)
}

func (h Handler) groupsBody(ctx context.Context, c application.ClassGroups) (*result[PupilGroups], error) {
	var staff []value.ID
	for _, v := range c.Divisions {
		for _, g := range v.Groups {
			staff = append(staff, g.Staff)
		}
	}
	names, err := h.service.School.StaffNames(ctx, staff)
	if err != nil {
		return nil, problem(err)
	}
	out := PupilGroups{ClassGroupID: c.Class.ID, Pupils: make([]PupilName, len(c.Pupils)), Divisions: make([]Division, len(c.Divisions)), Version: c.Version}
	ids := make([]value.ID, len(c.Pupils))
	for i, p := range c.Pupils {
		out.Pupils[i], ids[i] = PupilName{ID: p.ID, Name: p.Name}, p.ID
	}
	for i, v := range c.Divisions {
		out.Divisions[i] = Division{ID: v.ID, Name: v.Name, Groups: make([]PupilGroup, len(v.Groups)), Without: append([]value.ID{}, v.Without(ids)...)}
		for n, g := range v.Groups {
			out.Divisions[i].Groups[n] = PupilGroup{ID: g.ID, Name: g.Name, TeachingID: g.Teaching, StaffID: g.Staff, StaffName: named(names, g.Staff), StudentIDs: append([]value.ID{}, g.Pupils...)}
		}
	}
	return private(out), nil
}
