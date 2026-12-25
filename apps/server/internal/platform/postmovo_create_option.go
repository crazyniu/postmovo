package platform

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"unicode/utf8"
)

// ErrOptionInput is a value the network can't create, with the reason.
var ErrOptionInput = errors.New("the value can't be created")

// NewPublishingOption is a value to add to one of an account's collections.
type NewPublishingOption struct {
	Source      string
	Name        string
	Description string
	Secret      bool
	// Context is the value the new one belongs to, such as a section's board.
	Context string
}

// PublishingOptionCreator adds a value to a collection that
// PublishingOptionsProvider reads, such as a Pinterest board.
type PublishingOptionCreator interface {
	CreatePublishingOption(ctx context.Context, accessToken string, input NewPublishingOption) (DestinationOption, error)
}

// Pinterest's limits, from its API description v5 (read 2026-12-25). A board's
// name has none there; Pinterest's own page stops at 50.
const (
	pinterestBoardNameMax   = 50
	pinterestSectionNameMax = 180
)

// Check returns the value as the network takes it, or ErrOptionInput. A server
// that passes the call on checks it first, to answer with the reason.
func (o NewPublishingOption) Check() (NewPublishingOption, error) {
	o.Name, o.Description, o.Context = strings.TrimSpace(o.Name), strings.TrimSpace(o.Description), strings.TrimSpace(o.Context)
	limit := pinterestBoardNameMax
	switch o.Source {
	case "pinterest_boards":
	case "pinterest_sections":
		limit = pinterestSectionNameMax
		if o.Description != "" || o.Secret {
			return o, fmt.Errorf("%w: a section has only a name", ErrOptionInput)
		}
		if !pinterestProviderID.MatchString(o.Context) {
			return o, fmt.Errorf("%w: name the board of the section in context", ErrOptionInput)
		}
	default:
		return o, fmt.Errorf("%w: only pinterest_boards and pinterest_sections can be created", ErrOptionInput)
	}
	if o.Name == "" || utf8.RuneCountInString(o.Name) > limit {
		return o, fmt.Errorf("%w: the name needs 1 to %d characters", ErrOptionInput, limit)
	}
	return o, nil
}

func (p *PinterestAdapter) CreatePublishingOption(ctx context.Context, accessToken string, input NewPublishingOption) (DestinationOption, error) {
	input, err := input.Check()
	if err != nil {
		return DestinationOption{}, err
	}
	endpoint, body := p.apiURL()+"/boards", map[string]string{"name": input.Name}
	if input.Source == "pinterest_sections" {
		endpoint += "/" + url.PathEscape(input.Context) + "/sections"
	} else {
		body["privacy"] = "PUBLIC"
		if input.Secret {
			body["privacy"] = "SECRET"
		}
		if input.Description != "" {
			body["description"] = input.Description
		}
	}
	answer, err := DoJSON(ctx, http.MethodPost, endpoint, body, bearerHeaders(accessToken))
	if err != nil {
		return DestinationOption{}, fmt.Errorf("creating %s: %w", input.Source, err)
	}
	var created struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	if err := json.Unmarshal(answer, &created); err != nil {
		return DestinationOption{}, fmt.Errorf("decoding the new %s: %w", input.Source, err)
	}
	if created.ID == "" {
		return DestinationOption{}, fmt.Errorf("the new %s has no id", input.Source)
	}
	if created.Name == "" {
		created.Name = input.Name
	}
	return DestinationOption{Value: created.ID, Label: created.Name}, nil
}
