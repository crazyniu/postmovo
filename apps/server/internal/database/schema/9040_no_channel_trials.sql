-- PostMovo: nothing is kept of a channel once it was disconnected, also no hash
-- of it, because the networks' developer terms do not allow it. A second trial
-- is refused while the channel is still connected where it had its first one.
DROP TABLE channel_trials;
