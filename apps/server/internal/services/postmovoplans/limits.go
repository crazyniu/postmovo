package postmovoplans

const (
	// Unlimited marks a limit the plan does not have.
	Unlimited int64 = -1

	// MaxTags is how many tags an organization keeps on every plan.
	MaxTags = 250

	gigabyte = int64(1) << 30
)

// Limits are what a plan allows. A count of Unlimited has no limit.
type Limits struct {
	Channels                 int64
	ScheduledPostsPerChannel int64
	ScheduledThreads         int64
	Users                    int64
	Workspaces               int64
	// Ideas is how many ideas the organization keeps.
	Ideas int64
	// StorageBytes is how much media the organization keeps.
	StorageBytes int64
	// X reports whether the plan connects X channels.
	X bool
	// XPosts is how many posts go to X in a calendar month, without those of
	// a pack, and XReplies how many replies are read there. A free trial has
	// TrialXPosts and TrialXReplies instead.
	XPosts, XReplies int64
	// ChannelGroups reports whether the plan makes new channel groups.
	ChannelGroups bool
	// APIKeys and AppClients are how many of each a person keeps.
	APIKeys    int64
	AppClients int64
}

// planLimits is what each plan allows. The channels and X posts of the paid
// plans stand in packages.json. Somebody without a plan can connect channels
// and prepare posts; nothing goes out until they pick one, see
// RequirePublishing.
var planLimits = map[Plan]Limits{
	None: {
		Channels: 15, ScheduledPostsPerChannel: Unlimited, ScheduledThreads: Unlimited,
		Users: 1, Workspaces: 1, Ideas: Unlimited, StorageBytes: 1 * gigabyte,
		X: true, ChannelGroups: true, APIKeys: 1, AppClients: 1,
	},
	Free: {
		Channels: 3, ScheduledPostsPerChannel: 10, ScheduledThreads: 1,
		Users: 1, Workspaces: 1, Ideas: 100, StorageBytes: 2 * gigabyte,
		APIKeys: 1, AppClients: 1,
	},
	Essentials: {
		ScheduledPostsPerChannel: Unlimited, ScheduledThreads: Unlimited,
		Users: 1, Workspaces: 1, Ideas: Unlimited, StorageBytes: 20 * gigabyte,
		X: true, ChannelGroups: true, APIKeys: 3, AppClients: 3,
	},
	Team: {
		ScheduledPostsPerChannel: Unlimited, ScheduledThreads: Unlimited,
		Users: Unlimited, Workspaces: Unlimited, Ideas: Unlimited, StorageBytes: 100 * gigabyte,
		X: true, ChannelGroups: true, APIKeys: 5, AppClients: 5,
	},
	Agency: {
		ScheduledPostsPerChannel: Unlimited, ScheduledThreads: Unlimited,
		Users: Unlimited, Workspaces: Unlimited, Ideas: Unlimited, StorageBytes: 500 * gigabyte,
		X: true, ChannelGroups: true, APIKeys: 10, AppClients: 10,
	},
}

// limitsFor returns the plan's limits. An administrator can grant a paying
// customer more channels than the plan has.
func limitsFor(plan Plan, grantedChannels int) Limits {
	limits := planLimits[plan]
	if sold, paid := PackageOf(plan); paid {
		limits.Channels = max(sold.Channels, int64(grantedChannels))
		limits.XPosts, limits.XReplies = sold.XPosts, sold.XReplies
	}
	return limits
}

// planRank orders the plans from the smallest to the largest.
func planRank(plan Plan) int {
	switch plan {
	case Free:
		return 1
	case Essentials:
		return 2
	case Team:
		return 3
	case Agency:
		return 4
	default:
		return 0
	}
}
