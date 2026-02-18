package schema

type EditYamlInput struct {
	Path  string `json:"path" jsonschema:"absolute file path of the YAML to edit (must be registered in editable_yaml)"`
	Key   string `json:"key" jsonschema:"YAML key path using dot notation (e.g. server.port, items.0.name)"`
	Value string `json:"value" jsonschema:"new value to set"`
}

type EditYamlOutput struct {
	Message string `json:"message"`
}
