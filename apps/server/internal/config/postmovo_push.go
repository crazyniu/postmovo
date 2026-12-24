package config

// PostmovoPushServiceAccountEnv holds the JSON key of a Google service account
// that may send messages for the Firebase project the phone app belongs to.
// Without it push is off: the app is told so and does not ask for permission.
const PostmovoPushServiceAccountEnv = "POSTMOVO_PUSH_SERVICE_ACCOUNT"
