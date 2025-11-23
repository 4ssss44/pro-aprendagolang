package brain

import (
	"context"
	"database/sql"
	"log"
	"time"

	"github.com/aprendagolang/agent/agenda"
	"github.com/aprendagolang/agent/database"
	"google.golang.org/genai"
)

type Agent struct {
	client *genai.Client
	db     *sql.DB
	model  string
	config *genai.GenerateContentConfig
	memory []*genai.Content
	Debug  bool
}

func (a *Agent) SendMessage(ctx context.Context, input string) (*genai.GenerateContentResponse, error) {
	a.memory = append(a.memory, genai.NewContentFromText(input, genai.RoleUser))

	a.LogDebug("ask to LLM to generate content")
	resp, err := a.client.Models.GenerateContent(ctx, a.model, a.memory, a.config)
	if err != nil {
		log.Fatal("error: send_message", err)
	}

	memLen := len(a.memory)
	a.LogDebug("memory size: ", memLen)

	calls := len(resp.FunctionCalls())
	for calls > 0 {
		a.callFuncs(resp.FunctionCalls())
		if memLen < len(a.memory) {
			resp, err = a.client.Models.GenerateContent(ctx, a.model, a.memory, a.config)
			if err != nil {
				return nil, err
			}
		}

		calls = len(resp.FunctionCalls())
	}

	a.memory = append(a.memory, genai.NewContentFromText(resp.Text(), genai.RoleModel))

	return resp, nil
}

func (a *Agent) callFuncs(funcs []*genai.FunctionCall) {
	if len(funcs) > 0 {
		for _, f := range funcs {
			a.LogDebug("LLM invoke func: ", f.Name)

			switch f.Name {
			case "today":
				a.memory = append(a.memory, genai.NewContentFromFunctionCall(f.Name, f.Args, genai.RoleModel))
				a.memory = append(a.memory, genai.NewContentFromFunctionResponse(f.Name, map[string]any{
					"date": time.Now().Format("2006-01-02 15:04"),
				}, genai.RoleUser))
			case "current_year":
				a.memory = append(a.memory, genai.NewContentFromFunctionCall(f.Name, f.Args, genai.RoleModel))
				a.memory = append(a.memory, genai.NewContentFromFunctionResponse(f.Name, map[string]any{
					"year": time.Now().Format("2006"),
				}, genai.RoleUser))
			case "find_doctor_by_name":
				name := f.Args["name"].(string)
				doctor, err := database.FindDoctorByName(a.db, name)
				if err != nil {
					log.Fatal("error: find_doctor_by_name", err)
				}

				a.LogDebug("result: ", doctor)

				a.memory = append(a.memory, genai.NewContentFromFunctionCall(f.Name, f.Args, genai.RoleModel))
				if doctor == nil {
					a.memory = append(a.memory, genai.NewContentFromFunctionResponse(f.Name, map[string]any{
						"error": "Doctor not found",
					}, genai.RoleUser))
					continue
				}

				a.memory = append(a.memory, genai.NewContentFromFunctionResponse(f.Name, map[string]any{
					"id":          doctor.ID,
					"name":        doctor.Name,
					"specialty":   doctor.Specialty,
					"calendar_id": doctor.CalendarID,
				}, genai.RoleUser))
			case "get_doctors_by_specialty":
				specialty := f.Args["specialty"].(string)
				doctors, err := database.GetDoctorsBySpecialty(a.db, specialty)
				if err != nil {
					log.Fatal("error: get_doctors_by_specialty", err)
				}

				a.LogDebug("result: ", doctors)

				a.memory = append(a.memory, genai.NewContentFromFunctionCall(f.Name, f.Args, genai.RoleModel))
				if len(doctors) == 0 {
					a.memory = append(a.memory, genai.NewContentFromFunctionResponse(f.Name, map[string]any{
						"error": "No doctors found",
					}, genai.RoleUser))
					continue
				}

				a.memory = append(a.memory, genai.NewContentFromFunctionResponse(f.Name, map[string]any{
					"doctors": doctors,
				}, genai.RoleUser))

			case "list_specialties":
				specialties, err := database.ListSpecialties(a.db)
				if err != nil {
					log.Fatal("error: list_specialties", err)
				}

				a.LogDebug("result: ", specialties)

				a.memory = append(a.memory, genai.NewContentFromFunctionCall(f.Name, f.Args, genai.RoleModel))
				a.memory = append(a.memory, genai.NewContentFromFunctionResponse(f.Name, map[string]any{
					"specialties": specialties,
				}, genai.RoleUser))

			case "check_availability":
				calendarID := f.Args["calendar_id"].(string)
				date := f.Args["date"].(string)

				available, err := agenda.CheckAvailability(calendarID, date)
				if err != nil {
					log.Fatal("error: check_availability", err)
				}

				a.LogDebug("result: ", available)

				a.memory = append(a.memory, genai.NewContentFromFunctionCall(f.Name, f.Args, genai.RoleModel))
				a.memory = append(a.memory, genai.NewContentFromFunctionResponse(f.Name, map[string]any{
					"available": available,
				}, genai.RoleUser))
			case "create_appointment":
				calendarID := f.Args["calendar_id"].(string)
				title := f.Args["title"].(string)
				date := f.Args["date"].(string)

				event, err := agenda.CreateEvent(calendarID, title, date)
				if err != nil {
					log.Fatal("error: create_appointment", err)
				}

				a.LogDebug("result: ", event)

				a.memory = append(a.memory, genai.NewContentFromFunctionCall(f.Name, f.Args, genai.RoleModel))
				a.memory = append(a.memory, genai.NewContentFromFunctionResponse(f.Name, map[string]any{
					"event": event,
				}, genai.RoleUser))
			}
		}
	}
}

func (a *Agent) LogDebug(msg ...any) {
	if a.Debug {
		/*
			file, err := os.OpenFile("debug.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0666)
			if err != nil {
				log.Fatal(err)
			}
			defer file.Close()

			log.SetOutput(file)
		*/
		log.Println("##########################################")
		log.Println(msg)
		log.Println("##########################################")
	}
}
