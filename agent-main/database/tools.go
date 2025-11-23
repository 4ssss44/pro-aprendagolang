package database

import "google.golang.org/genai"

func GetTools() []*genai.Tool {
	return []*genai.Tool{
		{
			FunctionDeclarations: []*genai.FunctionDeclaration{
				{
					Name:        "find_doctor_by_name",
					Description: "Busca um médico pelo nome.",
					Parameters: &genai.Schema{
						Type: genai.TypeObject,
						Properties: map[string]*genai.Schema{
							"name": {
								Type:        genai.TypeString,
								Description: "The name of the doctor to find.",
							},
						},
						Required: []string{"name"},
					},
				},
				{
					Name:        "get_doctors_by_specialty",
					Description: "Retorna uma lista dos médicos com a especialidade informada.",
					Parameters: &genai.Schema{
						Type: genai.TypeObject,
						Properties: map[string]*genai.Schema{
							"specialty": {
								Type:        genai.TypeString,
								Description: "Especialidade do médico.",
							},
						},
						Required: []string{"specialty"},
					},
				},
				{
					Name:        "list_specialties",
					Description: "Lista todas as especialidades cadastradas no banco de dados.",
				},
			},
		},
	}
}
