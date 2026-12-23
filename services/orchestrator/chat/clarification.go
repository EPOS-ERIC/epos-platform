package chat

import (
	"encoding/json/v2"
	"errors"
	"strings"
)

type ClarificationOption struct {
	Label       string `json:"label"`
	Description string `json:"description,omitempty"`
	Recommended bool   `json:"recommended,omitzero"`
}

const askClarification = "ask_clarification"

var clarificationTool = modelTool{
	Type: "function",
	Function: toolDefinition{
		Name:        askClarification,
		Description: "Ask one focused question with one to three predefined answers when information is missing. Backoffice always adds a custom answer.",
		Parameters: []byte(`{
			"type": "object",
			"additionalProperties": false,
			"required": ["question", "options"],
			"properties": {
				"question": {"type": "string", "minLength": 1},
				"options": {
					"type": "array",
					"minItems": 1,
					"maxItems": 3,
					"items": {
						"type": "object",
						"additionalProperties": false,
						"required": ["label"],
						"properties": {
							"label": {"type": "string", "minLength": 1},
							"description": {"type": "string"},
							"recommended": {"type": "boolean", "description": "Use for at most one option, only when there is a reason to recommend it."}
						}
					}
				}
			}
		}`),
	},
}

func clarificationResult(call toolCall) (Result, error) {
	if call.Type != "function" || call.Function.Name != askClarification {
		return Result{}, completionError(errors.New("expected an ask_clarification tool call"))
	}

	var args struct {
		Question string                `json:"question"`
		Options  []ClarificationOption `json:"options"`
	}
	if err := json.Unmarshal([]byte(call.Function.Arguments), &args, json.RejectUnknownMembers(true)); err != nil {
		return Result{}, completionError(errors.New("invalid ask_clarification arguments"))
	}

	question := strings.TrimSpace(args.Question)
	if question == "" || len(args.Options) < 1 || len(args.Options) > 3 {
		return Result{}, completionError(errors.New("clarification requires a question and one to three options"))
	}

	labels := make(map[string]bool, len(args.Options))
	recommended := false
	for i := range args.Options {
		option := &args.Options[i]
		option.Label = strings.TrimSpace(option.Label)
		option.Description = strings.TrimSpace(option.Description)
		label := strings.ToLower(option.Label)
		if label == "" || labels[label] {
			return Result{}, completionError(errors.New("clarification option labels must be nonempty and distinct"))
		}

		if recommended && option.Recommended {
			return Result{}, completionError(errors.New("clarification may recommend at most one option"))
		}

		labels[label] = true
		recommended = recommended || option.Recommended
	}

	return Result{Message: question, ClarificationOptions: args.Options}, nil
}
