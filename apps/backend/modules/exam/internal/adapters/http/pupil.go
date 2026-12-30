package http

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/exam/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/grading"

	"github.com/cendekia-app/platform/apps/backend/modules/exam/internal/domain"
)

// StudentExam is what a pupil reads about an exam. The code is never part of it.
type StudentExam struct {
	ID           value.ID                  `json:"id" format:"uuid" maxLength:"36"`
	Title        string                    `json:"title" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$"`
	SubjectName  string                    `json:"subjectName" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$"`
	Minutes      int32                     `json:"minutes" minimum:"5" maximum:"300"`
	Instructions string                    `json:"instructions" maxLength:"2000" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$"`
	Questions    int32                     `json:"questions" minimum:"0" maximum:"100"`
	OpensAt      time.Time                 `json:"opensAt" format:"date-time" maxLength:"35"`
	ClosesAt     time.Time                 `json:"closesAt" format:"date-time" maxLength:"35"`
	State        string                    `json:"state" enum:"upcoming,open,running,finished,closed" maxLength:"8" doc:"closed: it closed and the pupil never started on screen."`
	SecondsLeft  int32                     `json:"secondsLeft" minimum:"0" maximum:"10000000" doc:"While running. The device counts down from it, whatever its own clock says."`
	EndsAt       *time.Time                `json:"endsAt,omitempty" format:"date-time" maxLength:"35" doc:"Present after a start."`
	FinishedAt   *time.Time                `json:"finishedAt,omitempty" format:"date-time" maxLength:"35" doc:"When the pupil handed in."`
	Guard        string                    `json:"guard" enum:"none,focus,locked" maxLength:"6" doc:"focus: the exam wants the full screen and locks when the pupil keeps leaving it. locked: it also starts only in Safe Exam Browser."`
	Held         bool                      `json:"held" doc:"Locked until a teacher lets the pupil go on."`
	Mark         *int32                    `json:"mark,omitempty" minimum:"0" maximum:"100" doc:"Once the teacher sent the marks to the grade book."`
	Rubrics      []grading.PublishedRubric `json:"rubrics,omitempty" maxItems:"100" doc:"The levels per essay question, with the mark."`
}

type StudentExams struct {
	Items []StudentExam `json:"items" maxItems:"500" doc:"Those of the class of today and those the pupil took, by opening time."`
}

type StudentExamOption struct {
	Letter  string     `json:"letter" maxLength:"1" pattern:"^[A-J]$" doc:"What to send for this option, whatever its place."`
	Picture *ExamMedia `json:"picture,omitempty"`
	Text    string     `json:"text" maxLength:"1000" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$"`
}

type StudentExamQuestion struct {
	ID             value.ID            `json:"id" format:"uuid" maxLength:"36"`
	Points         int32               `json:"points" minimum:"1" maximum:"100" doc:"Per line for statements and pairs, otherwise per question."`
	Kind           string              `json:"kind" enum:"choice,multiple,statement,match,short,essay" maxLength:"9"`
	Passage        string              `json:"passage" maxLength:"10000" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$"`
	PassagePicture *ExamMedia          `json:"passagePicture,omitempty"`
	Picture        *ExamMedia          `json:"picture,omitempty"`
	Audio          *ExamMedia          `json:"audio,omitempty"`
	Text           string              `json:"text" maxLength:"5000" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$"`
	Options        []StudentExamOption `json:"options" maxItems:"10" doc:"Choices, statements to judge, or the left sides of pairs."`
	Matches        []string            `json:"matches" maxLength:"1000" pattern:"^[^\\x00-\\x1f]*$" maxItems:"10" doc:"The right sides of pairs, lettered from A in this order."`
	Answer         string              `json:"answer" maxLength:"10000" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$" doc:"What the pupil sent last; empty or - when open."`
}

// StudentExamSheet travels sealed, so what passes between the server and the page of the pupil shows no question.
type StudentExamSheet struct {
	Questions []StudentExamQuestion `json:"questions" maxItems:"100" doc:"In the order of this pupil, without key."`
	Trace     int32                 `json:"trace" minimum:"0" maximum:"2147483647" doc:"Makes the hidden mark on this screen."`
}

type StudentExamSealed struct {
	Key  []byte `json:"key" maxLength:"88" format:"byte" contentEncoding:"base64" doc:"The public key of the server for this answer: an uncompressed P-256 point."`
	Data []byte `json:"data" maxLength:"6000000" format:"byte" contentEncoding:"base64" doc:"A nonce of 12 bytes and the text in AES-256-GCM. The key is HKDF-SHA-256 of the shared secret, with cendekia-exam-seal-1 as info and the sitting ID as additional data."`
}

type StudentExamRoom struct {
	Exam   StudentExam       `json:"exam"`
	Sealed StudentExamSealed `json:"sealed" doc:"The sheet in JSON."`
	Sheet  *StudentExamSheet `json:"sheet,omitempty" doc:"Never present. It tells what sealed holds once it is open."`
}

type StudentExamFile struct {
	MediaType string            `json:"mediaType" maxLength:"20" pattern:"^[a-z0-9/]*$"`
	Sealed    StudentExamSealed `json:"sealed" doc:"The bytes of the file."`
}

type StudentExamStart struct {
	StudentExamOpening
	Code  string `json:"code" maxLength:"20" pattern:"^[A-Za-z0-9 ]*$" doc:"What the teacher announced. It may be empty when the pupil goes on."`
	Proof string `json:"proof,omitempty" maxLength:"64" pattern:"^[0-9A-Fa-f]*$" doc:"For a locked exam: the configKey that Safe Exam Browser gives the page of this exam."`
}

// StudentExamDevice ties an exam to one screen at a time: the browser tab that holds the key.
type StudentExamDevice struct {
	Key       []byte `json:"key" minLength:"88" maxLength:"88" format:"byte" contentEncoding:"base64" doc:"The ECDSA public key of the browser tab: an uncompressed P-256 point. The tab that started or went on last counts."`
	Signature []byte `json:"signature" minLength:"88" maxLength:"88" format:"byte" contentEncoding:"base64" doc:"ECDSA with SHA-256, r and s, over lines joined by a line feed: cendekia-exam-1, the operation (start, answer, presence, finish or file), the sitting ID, and then for a start the seal key, the code and the proof; for an answer the question ID and the answer; for a presence the ID, kind and seconds of each event; for a file its ID and the seal key."`
}

type StudentExamOpening struct {
	StudentExamDevice
	Seal []byte `json:"seal" minLength:"88" maxLength:"88" format:"byte" contentEncoding:"base64" doc:"The ECDH public key for which the answer is sealed: an uncompressed P-256 point that lives as long as the page."`
}

type StudentExamHappened struct {
	ID      value.ID `json:"id" format:"uuid" maxLength:"36" doc:"Sent again with the same ID, it only adds how long it lasted."`
	Kind    string   `json:"kind" enum:"left,windowed,copied,pasted,inserted,screens" maxLength:"8"`
	Seconds *int32   `json:"seconds,omitempty" minimum:"0" maximum:"36000"`
	Ago     int32    `json:"ago" minimum:"0" maximum:"36000" doc:"Seconds between then and this request, by the device."`
}

type StudentExamReport struct {
	StudentExamDevice
	Events []StudentExamHappened `json:"events" maxItems:"20"`
}

type StudentExamPresence struct {
	Standing    string `json:"standing" enum:"working,held,moved,over" maxLength:"7"`
	Leaves      int32  `json:"leaves" minimum:"0" maximum:"500" doc:"How often the pupil left since the last release. A guarded exam locks at the third."`
	SecondsLeft int32  `json:"secondsLeft" minimum:"0" maximum:"10000000"`
}

type StudentExamAnswer struct {
	StudentExamDevice
	Answer string `json:"answer" maxLength:"10000" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$" doc:"Letters for a question with options (AC, BSB, or one letter for each pair), otherwise text. Empty leaves it open."`
}

type (
	startInput struct {
		SittingPath
		Body StudentExamStart
	}
	answerInput struct {
		SittingPath
		Item value.ID `path:"itemId" format:"uuid" maxLength:"36" doc:"Question ID in this exam."`
		Body StudentExamAnswer
	}
	reportInput struct {
		SittingPath
		Body StudentExamReport
	}
	openFileInput struct {
		SittingPath
		File value.ID `path:"fileId" format:"uuid" maxLength:"36" doc:"File ID of a question."`
		Body StudentExamOpening
	}
	finishInput struct {
		SittingPath
		Body StudentExamDevice
	}
	releaseInput struct {
		SittingPath
		Body ExamSeatRelease
	}
	seatInput struct {
		SittingPath
		Student value.ID `path:"studentId" format:"uuid" maxLength:"36" doc:"The student whose events are read"`
	}
)

func (h Handler) screenContracts(c app.Contracts) {
	app.Handle[arrangeInput, app.PrivateBody[ExamSitting]](c, "unit", "exam.result.update", huma.Operation{
		OperationID: "updateExamSitting", Method: "PUT", Path: sittedAt, Summary: "Change the day, or whether and when it is on screen", RequestBody: body("The whole arrangement."),
		Description: "Until the first pupil started or was recorded. The code stays." + always + changed + ", exam-has-answers.", Errors: []int{409, 412, 428},
	}, h.arrange)
	app.Handle[SittingPath, app.PrivateBody[ExamProgress]](c, "unit", "exam.result.read", huma.Operation{
		OperationID: "getExamProgress", Method: "GET", Path: sittedAt + "/progress", Summary: "Follow a class while it works on screen", Description: "Counts and states, no answer." + always + ".", Errors: []int{409},
	}, h.progress)
	app.Handle[extendInput, app.PrivateBody[ExamProgress]](c, "unit", "exam.result.update", huma.Operation{
		OperationID: "extendExamTime", Method: "POST", Path: sittedAt + "/extra-time", Summary: "Give one pupil more time", DefaultStatus: 200, RequestBody: body("The pupil and the minutes."),
		Description: "Opens an exam that was handed in, and starts one for a pupil who missed the opening hours." + always + changed + ", exam-state.", Errors: []int{409, 412, 428},
	}, h.extend)
	app.Handle[releaseInput, app.PrivateBody[ExamProgress]](c, "unit", "exam.result.update", huma.Operation{
		OperationID: "releaseExamSeat", Method: "POST", Path: sittedAt + "/release", Summary: "Let a pupil go on whose exam was locked", DefaultStatus: 200, RequestBody: body("The pupil."),
		Description: "The time went on meanwhile; more of it is a separate step." + always + ", exam-state.", Errors: []int{409},
	}, h.release)
	app.Handle[seatInput, app.PrivateBody[ExamSeatEvents]](c, "unit", "exam.result.read", huma.Operation{
		OperationID: "listExamSeatEvents", Method: "GET", Path: sittedAt + "/seats/{studentId}/events", Summary: "Read what happened around the exam of one pupil", Description: "No text and no picture, only what happened and when. The read is audited." + always + ".", Errors: []int{409},
	}, h.events)
	app.Handle[struct{}, app.PrivateBody[ExamBrowserFile]](c, "unit", "exam.result.read", huma.Operation{
		OperationID: "getExamBrowserFile", Method: "GET", Path: "/locked-browser", Summary: "Get the settings file of Safe Exam Browser", Description: "To open on the computers of the school. The same for every exam." + always + ".", Errors: []int{409},
	}, h.browserFile)
}

func (h Handler) pupilContracts(c app.Contracts) {
	const (
		own    = " Only the pupil's own account. Problems: child-not-found, exam-off"
		exams  = "/family/exams"
		one    = exams + "/{sittingId}"
		read   = "exam.student_exam.read"
		taking = "exam.student_exam.take"
	)
	app.Handle[struct{}, app.PrivateBody[StudentExams]](c, app.ChildScope, read, huma.Operation{
		OperationID: "listStudentExams", Method: "GET", Path: exams, Summary: "List one's own exams on screen", Description: "Without questions, until 30 days after closing. The read is audited." + own + ".",
	}, h.studentExams)
	app.Handle[startInput, app.PrivateBody[StudentExamRoom]](c, app.ChildScope, taking, huma.Operation{
		OperationID: "startStudentExam", Method: "POST", Path: one + "/start", Summary: "Begin an exam, or go on with it", DefaultStatus: 200, RequestBody: body("The code."),
		Description: "The time runs from the first start. Later ones, on any device, return the same questions, the answers and the time left. The questions are sealed for the page that asks." + own + ", exam-device, exam-code, exam-browser, exam-held, exam-closed.", Errors: []int{409},
	}, h.startExam)
	app.Handle[openFileInput, app.PrivateBody[StudentExamFile]](c, app.ChildScope, taking, huma.Operation{
		OperationID: "openStudentExamFile", Method: "POST", Path: one + "/files/{fileId}/open", Summary: "Get a picture or a sound of the exam", DefaultStatus: 200, RequestBody: body("The device."),
		Description: "Only while the pupil works on an exam that shows it." + own + ", exam-device.",
	}, h.openStudentFile)
	app.Handle[answerInput, noContent](c, app.ChildScope, taking, huma.Operation{
		OperationID: "saveStudentAnswer", Method: "PUT", Path: one + "/answers/{itemId}", Summary: "Save the answer to one question", DefaultStatus: 204, RequestBody: body("The whole answer."),
		Description: "The last one counts. Nothing is saved after the end." + own + ", exam-device, exam-held, exam-moved, exam-closed.", Errors: []int{409},
	}, h.saveStudentAnswer)
	app.Handle[reportInput, app.PrivateBody[StudentExamPresence]](c, app.ChildScope, taking, huma.Operation{
		OperationID: "reportStudentPresence", Method: "POST", Path: one + "/presence", Summary: "Say that the pupil is there, and what happened since", DefaultStatus: 200, RequestBody: body("The device and what it noticed."),
		Description: "Sent every 20 seconds. It changes no mark; the teacher sees it." + own + ", exam-device, exam-closed.", Errors: []int{409},
	}, h.presence)
	app.Handle[finishInput, app.PrivateBody[StudentExam]](c, app.ChildScope, taking, huma.Operation{
		OperationID: "finishStudentExam", Method: "POST", Path: one + "/finish", Summary: "Hand the exam in", DefaultStatus: 200, RequestBody: body("The device."),
		Description: "Repeating it changes nothing." + own + ", exam-device, exam-moved.", Errors: []int{409},
	}, h.finish)
}

func studentExam(x application.PupilExam) StudentExam {
	out := StudentExam{ID: x.ID, Title: x.Title, SubjectName: x.Subject, Minutes: x.Minutes, Instructions: x.Instructions, Questions: x.Questions, OpensAt: x.Opens, ClosesAt: x.Closes,
		State: x.State, EndsAt: x.EndsAt, FinishedAt: x.FinishedAt, Mark: x.Mark, Guard: x.Guard, Held: x.Held, Rubrics: x.Rubrics}
	if x.State == application.Running {
		out.SecondsLeft = x.SecondsLeft
	}
	return out
}

func (h Handler) studentExams(ctx context.Context, _ *struct{}) (*app.PrivateBody[StudentExams], error) {
	if h.room == nil {
		return nil, errNoDatabase
	}
	found, err := h.room.Exams(ctx)
	if err != nil {
		return nil, problem(err)
	}
	out := StudentExams{Items: make([]StudentExam, len(found))}
	for i, x := range found {
		out.Items[i] = studentExam(x)
	}
	return app.Private(out), nil
}

func (h Handler) startExam(ctx context.Context, in *startInput) (*app.PrivateBody[StudentExamRoom], error) {
	if h.room == nil {
		return nil, errNoDatabase
	}
	device, err := in.Body.prove("start", in.ID, encode(in.Body.Seal), in.Body.Code, in.Body.Proof)
	if err != nil {
		return nil, problem(err)
	}
	exam, asked, err := h.room.Start(ctx, in.ID, device, in.Body.Code, in.Body.Proof)
	if err != nil {
		return nil, problem(err)
	}
	sheet := StudentExamSheet{Questions: make([]StudentExamQuestion, len(asked)), Trace: domain.Trace(exam.ID, exam.Seed)}
	for i, q := range asked {
		c := q.Content
		body := StudentExamQuestion{ID: q.Item, Points: q.Points, Kind: q.Kind, Passage: c.Passage, PassagePicture: mediaBody(c.PassagePicture), Text: c.Text, Picture: mediaBody(c.Picture), Audio: mediaBody(c.Audio),
			Matches: q.Matches, Answer: q.Answer, Options: make([]StudentExamOption, len(c.Options))}
		for n, o := range c.Options {
			body.Options[n] = StudentExamOption{Letter: q.Letters[n], Text: o.Text, Picture: mediaBody(o.Picture)}
		}
		sheet.Questions[i] = body
	}
	plain, err := json.Marshal(sheet)
	if err != nil {
		return nil, problem(fmt.Errorf("write exam sheet: %w", err))
	}
	sealed, err := in.Body.close(plain, in.ID)
	if err != nil {
		return nil, problem(err)
	}
	return app.Private(StudentExamRoom{Exam: studentExam(exam), Sealed: sealed}), nil
}

func (h Handler) openStudentFile(ctx context.Context, in *openFileInput) (*app.PrivateBody[StudentExamFile], error) {
	if h.room == nil {
		return nil, errNoDatabase
	}
	device, err := in.Body.prove("file", in.ID, in.File.String(), encode(in.Body.Seal))
	if err != nil {
		return nil, problem(err)
	}
	file, err := h.room.File(ctx, in.ID, device, in.File)
	if err != nil {
		return nil, problem(err)
	}
	sealed, err := in.Body.close(file.Bytes, in.ID)
	if err != nil {
		return nil, problem(err)
	}
	return app.Private(StudentExamFile{MediaType: file.Type, Sealed: sealed}), nil
}

func encode(b []byte) string { return base64.StdEncoding.EncodeToString(b) }

// prove returns the ID of the device that signed this operation on this sitting with these words.
func (x StudentExamDevice) prove(operation string, sitting value.ID, words ...string) (value.ID, error) {
	return domain.Device{Key: x.Key, Signature: x.Signature}.Prove(append([]string{operation, sitting.String()}, words...)...)
}

func (x StudentExamOpening) close(plain []byte, sitting value.ID) (StudentExamSealed, error) {
	sealed, err := domain.Seal(plain, x.Seal, sitting.String())
	return StudentExamSealed(sealed), err
}

func (h Handler) done(err error) (*noContent, error) {
	if err != nil {
		return nil, problem(err)
	}
	return &noContent{}, nil
}

func (h Handler) saveStudentAnswer(ctx context.Context, in *answerInput) (*noContent, error) {
	if h.room == nil {
		return nil, errNoDatabase
	}
	device, err := in.Body.prove("answer", in.ID, in.Item.String(), in.Body.Answer)
	if err != nil {
		return nil, problem(err)
	}
	return h.done(h.room.Answer(ctx, in.ID, device, in.Item, in.Body.Answer))
}

func (h Handler) presence(ctx context.Context, in *reportInput) (*app.PrivateBody[StudentExamPresence], error) {
	if h.room == nil {
		return nil, errNoDatabase
	}
	events := make([]application.Happened, len(in.Body.Events))
	words := []string{}
	for i, e := range in.Body.Events {
		events[i] = application.Happened{ID: e.ID, Kind: e.Kind, Seconds: e.Seconds, Ago: e.Ago}
		lasted := ""
		if e.Seconds != nil {
			lasted = strconv.Itoa(int(*e.Seconds))
		}
		words = append(words, e.ID.String(), e.Kind, lasted)
	}
	device, err := in.Body.prove("presence", in.ID, words...)
	if err != nil {
		return nil, problem(err)
	}
	now, err := h.room.Presence(ctx, in.ID, device, events)
	if err != nil {
		return nil, problem(err)
	}
	return app.Private(StudentExamPresence{Standing: now.Standing, Leaves: now.Leaves, SecondsLeft: now.SecondsLeft}), nil
}

func (h Handler) finish(ctx context.Context, in *finishInput) (*app.PrivateBody[StudentExam], error) {
	if h.room == nil {
		return nil, errNoDatabase
	}
	device, err := in.Body.prove("finish", in.ID)
	if err != nil {
		return nil, problem(err)
	}
	x, err := h.room.Finish(ctx, in.ID, device)
	if err != nil {
		return nil, problem(err)
	}
	return app.Private(studentExam(x)), nil
}
