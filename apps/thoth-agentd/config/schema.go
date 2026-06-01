package config

import (
	"fmt"

	"github.com/invopop/jsonschema"
	"github.com/spf13/cobra"
)

func GenerateSchema() ([]byte, error) {
	r := new(jsonschema.Reflector)
	r.ExpandedStruct = true

	schema := r.Reflect(&AgentConfig{})
	data, err := schema.MarshalJSON()
	if err != nil {
		return nil, fmt.Errorf("marshal json schema: %w", err)
	}
	return data, nil
}

func SchemaCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "schema",
		Short: "Generate JSON Schema for AgentConfig",
		RunE: func(cmd *cobra.Command, args []string) error {
			data, err := GenerateSchema()
			if err != nil {
				return err
			}
			fmt.Println(string(data))
			return nil
		},
	}
}
