package platform

import "context"

const tiktokPrivacyLevels = "tiktok_privacy_levels"

func (i tiktokCreatorInfo) privacyOptions() []DestinationOption {
	options := make([]DestinationOption, 0, len(i.PrivacyLevelOptions))
	for _, option := range i.PrivacyLevelOptions {
		options = append(options, DestinationOption{Value: option, Label: tiktokPrivacyLabel(option)})
	}
	return options
}

// ListDestinationOptions answers the composer when an author turns "send to the
// inbox" off: the audience is asked for again before the account's limits are.
func (t *TikTokAdapter) ListDestinationOptions(ctx context.Context, accessToken string, _ DestinationOptionsInput) (map[string][]DestinationOption, error) {
	info, err := t.loadCreatorInfo(ctx, accessToken)
	if err != nil {
		return nil, err
	}
	return map[string][]DestinationOption{tiktokPrivacyLevels: info.privacyOptions()}, nil
}
