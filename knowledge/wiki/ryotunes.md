# Ryotunes music

To start Ryotunes and play music, first check that `ryotunes-cli` is installed. Run `ryoni tool exec ryotunes-cli search '{"query":"kanye west"}'`. Search returns complete track objects but does not start playback. For an artist-only request choose a matching track; ask only if the artist is ambiguous. Run `ryoni tool exec ryotunes-cli play '<JSON>'` with `{"item":<selected track object>}`. Verify with `ryoni tool exec ryotunes-cli get_playback`; never invent track IDs.

Search contacts the selected provider and can fail or need an account. `play` changes the queue and playback. Opening the app alone does not play a song. `ryoni tool exec` returns stdout, stderr, exit_code and truncation flags. Parse stdout as JSON, check the exit code and do not select from truncated output.

Every `ryoni tool exec` asks the person first unless their rules allow commands. An approved command runs outside the Shield as the person. Never bypass approval or the Oni switch, change providers or sign in without authorization.

After playback, verify that `now.videoId` matches the selected track's `video_id`, `paused` is false and `position` advances in a later snapshot. A successful command or matching title does not prove audible output. Report connection, provider and playback failures instead of claiming success.

Use `ryotunes-cli --help` and `ryotunes-cli methods` to discover the installed interface without connecting to its daemon. A reachable Ryotunes daemon is required for playback. Availability and methods depend on the installed version; Ryotunes is an optional, independent application.
