package schema

type WriteFileInput struct {
	Path    string `json:"path" jsonschema:"file path to write"`
	Content string `json:"content" jsonschema:"content to write to the file"`
}

type WriteFileOutput struct {
	Message string `json:"message"`
}
