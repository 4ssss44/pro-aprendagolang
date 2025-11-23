package agenda

import "google.golang.org/genai"

func GetTools() []*genai.Tool {
	return []*genai.Tool{
		{
			FunctionDeclarations: []*genai.FunctionDeclaration{
				{
					Name:        "check_availability",
					Description: "Verifica se determinada data está disponível no calendário de um médico para agendamento de consulta",
					Parameters: &genai.Schema{
						Type: genai.TypeObject,
						Properties: map[string]*genai.Schema{
							"calendar_id": {
								Type:        genai.TypeString,
								Description: "The ID of the calendar to check availability in.",
							},
							"date": {
								Type:        genai.TypeString,
								Description: "The date to check in the format YYYY-MM-DD HH:mm.",
							},
						},
						Required: []string{"calendar_id"},
					},
				},
				{
					Name:        "create_appointment",
					Description: "Cria um novo agendamento de consulta utilizando o ID do calendário do médico.",
					Parameters: &genai.Schema{
						Type: genai.TypeObject,
						Properties: map[string]*genai.Schema{
							"calendar_id": {
								Type:        genai.TypeString,
								Description: "The ID of the calendar to create the event in.",
							},
							"title": {
								Type:        genai.TypeString,
								Description: "The title of the event.",
							},
							"date": {
								Type:        genai.TypeString,
								Description: "The date and time of the event in the format YYYY-MM-DD HH:mm.",
							},
						},
						Required: []string{"calendar_id", "title", "date"},
					},
				},
			},
		},
	}
}
