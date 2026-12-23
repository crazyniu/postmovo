package publicationbuilder

import "github.com/openpost/backend/internal/ai"

var optionMediaTreatments = []string{"none", "use_source", "attach_image", "attach_video"}

func optionsDirectionSchema(input BuildInput) *ai.JSONSchema {
	direction := directorResponseSchema(input.Destinations, input).Schema
	properties := direction["properties"].(map[string]any)
	media := mediaPlanSchema()
	mediaProperties := media["properties"].(map[string]any)
	mediaProperties["treatment"] = map[string]any{"type": "string", "enum": optionMediaTreatments}
	properties["media"] = media
	decisions := properties["destinations"].(map[string]any)["items"].(map[string]any)
	decisions["properties"].(map[string]any)["media"] = media
	decisions["required"] = append(decisions["required"].([]string), "media")
	option := schemaObject(map[string]any{"label": schemaString(1, 100), "direction": direction}, "label", "direction")
	return &ai.JSONSchema{Name: "openpost_four_post_directions", Schema: schemaObject(map[string]any{"options": schemaArray(option, 4, 4)}, "options")}
}

func optionsOutputSchema(input BuildInput) *ai.JSONSchema {
	variants := make([]map[string]any, 0, len(input.Destinations))
	for _, destination := range input.Destinations {
		policy, _ := policyFor(destination.Platform)
		schema := adapterResponseSchema(destination, policy, sourceReferenceCatalogFor(input)).Schema
		props := schema["properties"].(map[string]any)
		media := mediaPlanSchema()
		mediaProps := media["properties"].(map[string]any)
		mediaProps["treatment"] = map[string]any{"type": "string", "enum": optionMediaTreatments}
		props["media"] = media
		segments := props["segments"].(map[string]any)
		body := segments["items"].(map[string]any)["properties"].(map[string]any)["body"].(map[string]any)
		body["minLength"] = 0
		variants = append(variants, schema)
	}
	plan := map[string]any{"anyOf": variants}
	if len(variants) == 1 {
		plan = variants[0]
	}
	option := schemaObject(map[string]any{
		"destinations": schemaArray(plan, 1, len(input.Destinations)),
		"skipped":      schemaArray(schemaObject(map[string]any{"account_id": schemaString(1, 160), "platform": schemaString(1, 80), "reason": schemaString(1, 800)}, "account_id", "platform", "reason"), 0, len(input.Destinations)),
	}, "destinations", "skipped")
	return &ai.JSONSchema{Name: "openpost_four_complete_posts", Schema: schemaObject(map[string]any{"options": schemaArray(option, 4, 4)}, "options")}
}
