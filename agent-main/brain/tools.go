package brain

import "google.golang.org/genai"

func internalTools() []*genai.Tool {
	return []*genai.Tool{
		{
			FunctionDeclarations: []*genai.FunctionDeclaration{
				{
					Name:        "today",
					Description: "Get the current date and time.",
				},
				{
					Name:        "current_year",
					Description: "Get the current year.",
				},
			},
		},
	}
}
