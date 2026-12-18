package accountfeatures

// PostMovo fork: as in Buffer, a connected channel reads its comments and
// insights until someone turns them off. A stored choice still wins, and
// messaging and growth keep upstream's opt-in.
func postmovoDefaultOn(feature string) bool {
	return feature == FeatureEngagement || feature == FeatureAnalytics
}
