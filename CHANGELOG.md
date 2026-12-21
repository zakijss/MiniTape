# Changelog

All notable changes are listed here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow
[Semantic Versioning](https://semver.org/).

## [Unreleased]

### Added

- Usage data, off unless you turn it on: asked once on first run, with a row in Settings to change it. When on, it sends a random install ID, the app's name and version, the device model and Onion version, and which screens you open and for how long. The data passes through Cloudflare; the server keeps the country and not your address. The README's Privacy section says the same.
- An About screen (Settings) with the release, device, Onion version and free memory.
- On this card: All songs, A to Z, and Search for the card's artists, albums and songs.
- Holding Left or Right on Now Playing keeps seeking.
- Album lists go past 100: More albums loads the next 100.

### Changed

- X on Now Playing asks before it clears a queue of more than one song.

### Fixed

- The music stops when the player is killed or crashes, and music left playing by an earlier player stops on the next start.
- A song is not scrobbled twice after the service restarts.

### Security

- A password is never sent over plain http outside the tailnet or this device, and a downloaded song's file name includes its server.

## [1.4.1] - 2026-12-07

### Fixed

- An HTTPS error caused by the device's clock being behind now says so, with the date the device thinks it is and how to set the clock (MiniDeck 1.3.3).

## [1.4.0] - 2026-11-28

### Added

- START on a song, while another plays, puts it next in the queue: in an album, a playlist, Search, Starred and a folder on the card. The header says "Up next" and the song's name. With nothing playing, or a station, START plays from the song as before.
- Y in the queue shuffles the songs after the current one.

### Changed

- The album and playlist page keeps room for the year and the count of songs under the cover while the mini player shows.
- The queue's footer shows Y Shuffle instead of SELECT, which did what B does there.
- The song playing reads "paused" in an album or other list while it is paused, as it does in the queue.
- Dependencies updated: MiniDeck 1.3.2, newer root certificates.

### Fixed

- A song set aside to play next, then skipped before it started, kept downloading, and the next song's download waited behind it. Without room on the card it held 8 MB of memory until the next song change.
- Timed lyrics a server lists out of order (a chorus once with each of its times) are put in time order, so the line highlighted is the one sung.
- A server login that couldn't be saved no longer stays in memory, where saving another setting later would have written it.

## [1.3.0] - 2026-11-20

### Added

- Radio, on the first screen, with or without a server: stations from radio-browser.info by popularity, trending, genre, country and language, a search by name, and the server's own internet radio stations (Subsonic `getInternetRadioStations`) when it has some. Only stations in formats the device plays are listed, 100 to a list.
- Favourites: X in a list of stations, or R2 on Now Playing, stars a station. They are kept in `App/MiniTape/radio-favourites.json`.
- Radio > Options: sort by the list's own order (the default), popularity, trending, name or bit rate, for every list of stations; and, for every list but Favourites, show or hide stations that failed the directory's last check, MP3 and AAC only, and a lowest bit rate (64 or 128 kbit/s).
- Now Playing on a station shows LIVE, the time listened, the format and bit rate, and the song the station sends as its title (ICY metadata). L1 and R1 go to the previous and next station in the list.
- Stations play through the relay like songs, so HTTPS streams, background playback and the pause for games work. Old SHOUTcast servers that answer "ICY 200 OK" work too. A stream that drops is connected again, up to five times in a row. A stops a station and tunes in again live instead of holding it paused, and its hint says Stop or Tune in.
- Lists of stations are kept on the card (stations for 6 hours, genres, countries and languages for a week) and shown from there when the directory can't be reached.
- The last station is kept for the next start, like a song. Stations aren't scrobbled; starting one counts a listen with the directory, as it asks players to.

## [1.2.1] - 2026-11-19

### Fixed

- Counts read "1 album" and "1 artist" instead of "1 albums" and "1 artists".

## [1.2.0] - 2026-11-19

### Added

- Music on the SD card: **On this card** on the first screen plays the songs in `Media/Music` (or `music_dir` in `settings.json`) by folder, artist or album, through the same player, with the sleep timer, background playback and the menu ticker. It works offline and with no server: the first start can skip the server. MP3, FLAC, Ogg, Opus, M4A, AAC and WAV.
- Tags, lengths and track numbers are read from the files (ID3, Vorbis comments, MP4), and covers from `cover.jpg`, `folder.jpg` or `front.jpg` in the folder. The index is kept on the card; Y reads the folder again.
- Lyrics for songs on the card, from a `.lrc` file next to the song or from its tags. Songs from the card go to Last.fm and ListenBrainz when they are tagged with an artist.
- Repeat: L2 on Now Playing goes through repeat all, repeat one and off.
- The queue, the song playing and the time in it are saved, and the next start opens on them, paused: A plays on. The place is written every 10 seconds while music plays, so a device that loses power picks up close to where it was. Server songs are dropped when another server (or none) is set up, and songs on the card when their files are gone.
- Down on Now Playing lists the whole queue with the current song marked. A plays a song, X takes one out, L2 and R2 move one up or down.
- Left and Right in Artists, and in Albums and Folders on the card, go to the first entry of the previous or next letter. Server artists follow the server's own letters.
- Covers inside the files on the card (ID3, FLAC and Ogg pictures, MP4 covr) when the folder has no cover picture. They are read when first shown, up to 8 MB each, and kept scaled in the cache.

### Changed

- A held Up or Down stops at the first or last row of a list instead of going round to the other end.

### Fixed

- A song played again (after Stop, or a one-song queue) is sent to Last.fm, ListenBrainz and the server as a new play. Before, it counted only once.
- In Search and Starred, song lengths and the playing mark showed on the wrong rows when albums were listed above the songs, and artists lost their icon.
- After switching servers, covers, lyrics and stars kept in memory from the old server are dropped, so another server's albums can't show them.
- Lyrics no longer crash the screen for a song the server lists without an id.
- A server can no longer make MiniTape read files on the card: songs from a server never count as files on the card, and covers and lyrics are read only from ordinary files inside the music folder, a cover at most 8 MB.
- Playing a folder queues at most 500 songs around the one chosen, instead of every song below it.
- A song that ends as soon as it starts (an empty or unreadable file) stops with an error instead of starting again and again with repeat on, each time counted as a play.
- A file with thousands of empty WAV chunks or MP4 boxes is read only so far, instead of keeping the card busy.
- The queue list ignores an older reading of the queue that arrives late, and the selection moves with a song only once the player has moved it.

## [1.1.1] - 2026-11-12

### Changed

- Reaches the WireGuard and NetBird networks MiniScale 1.2 can join, through its proxy (MiniDeck 1.1.0).

## [1.1.0] - 2026-11-12

### Added

- Y refreshes a list from the server; lists still open at once from the copy on the card.
- Search, on the first screen: artists, albums and songs.
- X shuffles an album or playlist.
- Left and Right go back or forward 10 seconds in a song.
- R2 on Now Playing stars or unstars the song.
- L2 and R2 jump to the top and the bottom of a list.
- START plays an album from an artist's page.
- A sleep timer: SELECT on Now Playing pauses the music after 15 to 90 minutes, or at the end of the song. It keeps counting with MiniTape closed.

### Fixed

- Holding a button no longer repeats it, except to scroll: a held A paused and played over and over.
- "1 song", not "1 songs".

### Changed

- Dependencies updated: golang.org/x/image 0.48.0, x/sys 0.50.0, x/text 0.44.0, newer root certificates; Go 1.27.4.

## [1.0.3] - 2026-11-08

### Changed

- A failed token check asks whether to keep the token anyway.
- Settings has the title "Music server", like its menu entry.
- Shuffle on an empty server says to add some music to it.
- "Can't start ffplay" starts with a capital.
- Grey and red small text is easier to read (MiniDeck 1.0.3).

## [1.0.2] - 2026-11-03

### Fixed

- A server sending a cover image with a huge declared size (for example 65535x65535 JPEG) could get past the size check on the device and run it out of memory; such covers are now refused.

## [1.0.1] - 2026-11-02

### Fixed

- The on-screen keyboard now shows how to leave it: B on an empty field goes back, and the footer shows B Back, or MENU Cancel once there is text (MiniDeck 1.0.1).

## [1.0.0] - 2026-11-02

### Added

- The first release: browsing, background playback with an on-screen ticker, lyrics, pixel-art covers, Last.fm and ListenBrainz scrobbling, songs downloaded ahead to the card with bit rate steps, and real-time audio scheduling. Settings for the streaming quality, the room for downloaded songs (and clearing them), the menu ticker, background playback and cover art.

[Unreleased]: https://github.com/zakijss/MiniTape/compare/v1.4.1...HEAD
[1.4.1]: https://github.com/zakijss/MiniTape/compare/v1.4.0...v1.4.1
[1.4.0]: https://github.com/zakijss/MiniTape/compare/v1.3.0...v1.4.0
[1.3.0]: https://github.com/zakijss/MiniTape/compare/v1.2.1...v1.3.0
[1.2.1]: https://github.com/zakijss/MiniTape/compare/v1.2.0...v1.2.1
[1.2.0]: https://github.com/zakijss/MiniTape/compare/v1.1.1...v1.2.0
[1.1.1]: https://github.com/zakijss/MiniTape/compare/v1.1.0...v1.1.1
[1.1.0]: https://github.com/zakijss/MiniTape/compare/v1.0.3...v1.1.0
[1.0.3]: https://github.com/zakijss/MiniTape/compare/v1.0.2...v1.0.3
[1.0.2]: https://github.com/zakijss/MiniTape/compare/v1.0.1...v1.0.2
[1.0.1]: https://github.com/zakijss/MiniTape/compare/v1.0.0...v1.0.1
[1.0.0]: https://github.com/zakijss/MiniTape/releases/tag/v1.0.0
