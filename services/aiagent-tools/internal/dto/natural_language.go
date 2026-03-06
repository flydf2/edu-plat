package dto

type NaturalLanguageToJSONRequest struct {
	NaturalLanguage string `json:"natural_language"`
	ExpectedSchema  string `json:"expected_schema,omitempty"`
	Model           string `json:"model,omitempty"`
}

type NaturalLanguageToJSONResponse struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}
