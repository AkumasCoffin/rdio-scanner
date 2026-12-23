# Change log

## Unreleased

### In 6.14.6-beta.7

- **Talkgroup buttons are one height again on wide screens.** The change in
  beta.5 that lets a long label wrap on phones applied everywhere, so on a
  desktop one long name made its whole row several lines tall.

### In 6.14.6-beta.6

- **Patched calls play if any of their talkgroups is enabled.** A patched
  transmission went out when its first copy arrived, naming only that copy's
  talkgroup. Listeners with that talkgroup off and a patched one on were
  passed over, and when the other copies landed they were sent a correction
  to a call they did not have. They are now sent the call itself, once. The
  webapp's wait-for-transcript hold, and avoid and hold in the Android app,
  also looked only at the main talkgroup, and now count the patched ones.

### In 6.14.6-beta.5

- **Talkgroup selection fits a phone screen.** The preset buttons (ADD,
  EXPORT, IMPORT, and each preset's ON, OFF, edit and delete) ran off the
  right of the screen. They now drop under the heading and share the width,
  and a preset's full name shows. Talkgroup buttons are three to a row on
  phones, and long labels wrap instead of being cut off. Desktop is unchanged.
- **No more "works natively" popup.** Phones no longer get a snackbar after
  ten seconds pointing to the app stores.

### In 6.14.6-beta.4

- **Share links open on the call's own conversation.** A `?call=` link set the
  search to the call's whole day, every channel. It now shows the call's
  talkgroup from five minutes before the call to five minutes after, with the
  other filters cleared, so the calls around it are what you see.
- **Share links find their call.** While the call's details loaded, the link
  searched with the filters left from last time and paged through up to 2,000
  calls looking for one that was not in that list: the list scrolled a long
  way and stopped without showing it. It now waits for the call, searches
  around it, and then goes to the row.
- **A linked call stays highlighted until it has been played**, instead of
  fading after eight seconds. A link to a call that never loads falls back to
  a normal list after ten seconds.

### In 6.14.6-beta.3

- **Queued calls play in the order they happened.** Calls reach a listener in
  the order the server received them, and a recorder uploads a transmission
  when it ends, so a long one lands after shorter ones that began later. The
  queue played them as received: a reply could come before the question, and
  the call marked as playing hopped up and down the search list. A call
  waiting in the queue is now placed by its own time, in the webapp and the
  Android app. Nothing is delayed for it — only calls that were already
  waiting are reordered.
- **Live update keeps the search list in time order.** New calls were stacked
  on top of the list as they were received, so a call received late sat above
  calls that began after it. Each new call now joins the list where its time
  puts it.
- **Saving the configuration no longer rewrites every talkgroup and unit.**
  A save used to write every talkgroup and unit on the server, two statements
  each, whatever had been edited. On a server with 5,000 talkgroups and 20,000
  units that took about 25 seconds on PostgreSQL and longer on MariaDB, to
  change one setting. Only the rows that differ from what is stored are
  written now, and new rows go in many to a statement, so the same save takes
  well under a second on PostgreSQL and about a second and a half on MariaDB.
  A large import is quicker for the same reason.
- **The admin page sends only the sections that were edited.** It compared
  each section with what the server had sent, and the two are never written
  the same way, so systems, options, patches and dirwatches were sent on
  every save. It also rebuilt the whole form twice after each save, once for
  the reply and once for the copy the server pushes to every open admin page.

### In 6.14.6-beta.2

- **Patches can be detected without being defined.** A new **Auto detect
  patches** switch on the Patches tab of the admin page, off by default. With
  it on, two calls on different talkgroups of one system that carry the same
  radio ID and are stamped within the duplicate detection time frame of each
  other are treated as one patched transmission: the first to arrive is kept,
  the other talkgroup is added to it, and it shows PATCH and reaches listeners
  of either talkgroup, as a defined patch does. A call with no radio ID is
  never matched, and a talkgroup that belongs to a defined patch is left to
  that patch. While the switch is on, calls with a radio ID are forwarded
  downstream about two seconds later than before, so that the forwarded call
  carries the patch.

### In 6.14.6-beta.1

A test build, to find out why some calls arrive under the wrong system.

- **A call rejected for having no matching system and talkgroup says what it
  was uploaded as.** The log line now ends with the system, talkgroup and
  group names the upload carried. A forwarding rdio sends those from its own
  configuration, so they show whether the sender really holds the call under
  that system number or the number changed on the way.

## Released

## Version 6.14.5

Pairs with stream 0.1.4.

- **Fixed: a plugin's stylesheet could fail to apply when two plugins had
  styles.** The webapp keeps plugin styles at the end of the page head, and
  with two or more it moved each behind the other on every frame, for as long
  as the page was open. A stylesheet loaded from a file is fetched again each
  time it is moved, so it never stayed applied: the stream overlay drew as a
  column of plain text, most often over a slower or uncached connection. The
  same loop ran on the main page, where it only cost work. Stream 0.1.4 avoids
  it on servers up to 6.14.4.

## Version 6.14.4

Three pre-releases led here; what each added is kept under its own heading.
The Android app's system messages were not run on a device before release;
they were confirmed showing on a phone afterwards.

### Since 6.14.4-beta.3

Pairs with system-messages 1.2.1.

- **Android: two more colours for each kind of system message**, matching the
  plugin from 1.2.0 — teal and pink for system messages, orange and grey for
  maintenance. The beta.3 app shows a teal or pink message in green.
- **Fixed, Android: the messages card could open by itself.** Left open when
  the last message went away, it came back over the display when the next
  message arrived.
- **Fixed, Android: the messages could still blink on a quick reconnect**,
  when the wait for an answer from the connection before ran out during the
  new one.

### New in 6.14.4-beta.3

Follows a review of the system messages work. Pairs with system-messages 1.1.1.

- **Android: system messages have their own colours per kind**, matching the
  plugin from 1.1.0 — green, yellow or purple for system messages; blue, amber
  or red for maintenance. Yellow was missing from the app and showed as blue.
- **Fixed, Android: a dropped connection blanked the messages** and closed the
  card under anyone reading it, and the card stayed closed. The list is kept
  through a reconnect, and dropped when the session ends, the server changes,
  or a reconnect goes unanswered.
- **Fixed, Android: a message of a kind the app did not know could not be
  reopened** once closed.
- **Fixed: the plugin update check could still report the previous version**
  after a large push. It found the branch's commit through an endpoint whose
  answer grows with the commit, and gave up silently past a size limit. It now
  asks for the branch.
- **Plugin cards in the admin are marked** with their plugin id, and their
  Settings button with a stable anchor, so a plugin with a settings panel of
  its own can open it from there.

### New in 6.14.4-beta.2

- **The Android app shows system messages.** The new System Messages plugin
  posts system and maintenance messages to listeners; the app now shows them
  above the display as the webapp does — one row per message in its colour,
  closable, with a card listing them all. Nothing changes on a server without
  the plugin. Built and linted, not yet run on a device.
- **Fixed: Check for updates offered the previous plugin version** for up to
  five minutes after a plugin was published. Plugin manifests were read by
  branch name through a cache that holds each path for five minutes; they are
  now read at the commit the branch points to.

### In 6.14.4-beta.1

Everything below is in 6.14.4-beta.1. It came out of an end-to-end sweep of the
server, the webapp, the Android app and the plugins: each item was reproduced
first — by a failing test, or against a running server — and the server suite
now runs clean on SQLite, PostgreSQL 16 and MariaDB 10.11, and under the race
detector.

### Security and access

- **Fixed: the admin configuration could be read without logging in.** The
  admin WebSocket added a connection to its broadcast list before asking for a
  token, so a connection that never sent one received the full configuration —
  access codes, API keys, downstream credentials — on the next save. A token is
  now required first. The same loop could also stop for good on one failed
  write, hanging every later save.
- **Fixed: the search box could run SQL on MySQL and MariaDB.** Search text was
  spliced into the statement. It is now a bound parameter, in the webapp search
  and in `/api/v1/calls?q=`. On Postgres a `?` in the term found nothing, and on
  every backend `%` and `_` acted as wildcards; all three are fixed with it.
- **Fixed: an expired, over-limit or deleted access code still worked** for a
  client that ignored the refusal. The connection limit was also off by one.
- **Fixed: a transcript could be read by id without access to its call.**
  Needs transcripts 1.0.13 or later.
- **Fixed: Logout did not reach the server**, so the session stayed valid.
- Built with Go 1.26.11, which clears two standard-library vulnerabilities.

### Calls lost, or the server stopped

- **Fixed: one new unit could stall ingest for seconds.** A call that taught
  the server anything — a single unit id it had not seen — rewrote every unit
  and talkgroup of every system while no other call was taken in: two seconds
  on Postgres for 1,500 talkgroups and 3,000 units. Only what changed is
  written now; the same case takes four milliseconds.
- **Fixed on Postgres: after a group or tag was added in the admin, the next
  one the server created itself failed, and the call carrying it was dropped.**
- **Fixed: a plugin calling a server function from a timer with an argument
  missing crashed the whole server.**
- **Fixed: a file with no underscore in a DSDPlus folder crashed the server.**
- **Fixed: saving any setting stopped every directory watch until restart**,
  and a burst of files could end a watch for good.
- **Fixed: the duplicate-call window was a second wide on one side and zero on
  the other** on Postgres and MySQL, discarding real calls and keeping true
  duplicates.
- **Fixed: an upload with `source=-1` was dropped**, and calls created by a
  plugin were stored without their units or frequencies.
- **Fixed on MySQL and MariaDB: a server stopped during a migration could not
  start again.**
- **Changed: an upload with no usable timestamp is refused** with "no
  datetime". It used to be stored dated year 1 and deleted by the next prune.

### Configuration

- **Fixed: deleting an entry and adding one in the same save kept the deleted
  one** — including a revoked API key or access code.
- **Fixed: a failed read of the configuration could empty it.** The next write
  then deleted every system and talkgroup; a server with access codes became
  open to everyone; and the admin password fell back to the default.
- **Fixed: an API key limited to particular systems was refused during every
  config save**, and `user-add` / `user-remove` failed once any entry was
  scoped.
- **Fixed: a failed save threw away the admin's unsaved edits**, pressing Enter
  in a search box saved the whole configuration unvalidated, the bulk talkgroup
  editor's Group and Tag menus were empty, and editing a patch's members reset
  its ranking.
- **Fixed: a plugin editing one system deleted every talkgroup and unit.**

### Retention, search and logs

- **Fixed: retention ran off the server's local clock.** A server in Sydney
  pruned calls and logs eleven hours early.
- **Fixed: transcripts were never deleted with their calls.** They are now
  removed after each prune, in batches — the first prunes after upgrading will
  clear what has accumulated.
- **Fixed on Postgres: a restart could give a new call a deleted call's id**,
  and with it that call's transcript.
- **Fixed on Postgres: the transcript search index was built twice.** The
  duplicate is dropped on the first start.
- **Fixed on SQLite: the time-of-day filter matched nothing.**
- **Fixed: the Logs date filter showed the wrong day** when reading newest
  first.

### Plugins

- **Removed: the built-in stream overlay.** `/stream` belongs to the stream
  plugin now; the webapp's own copy was still there and always won the address,
  so the plugin's overlay never appeared. Layouts carry over unchanged, from
  browser storage and from exported files. Edit with Ctrl+E on the overlay; the
  edit button on the main screen went with the built-in page. A server without
  the plugin has no overlay page.
- **Fixed: Uninstall → "Remove data" removed nothing.**
- **Fixed on MySQL and MariaDB: a plugin read a stored `false` as true**, so
  the transcripts "don't transcribe this system" switch never took effect.
- **Fixed on Postgres: text inside quotes in a plugin's SQL was rewritten**,
  backticks to double quotes and `?` to a placeholder.
- **Fixed: an auto-increment column was given no key**, and a table name too
  long for the database was accepted and then cut off.
- **Fixed: a plugin that failed to start left its handlers registered.**

### Import and migration

- **Fixed: importing a database from before 6.14 left its transcripts behind**,
  with the per-system switches and provider settings.
- **Fixed: a refused import had already replaced the target's transcripts.**

### Android

- **Fixed: the app could get stuck reconnecting** on two frames the server
  sends. The server no longer sends them either, for installed builds.

## Version 6.14.3

### Migrating from the original rdio-scanner

The original project stopped at v6.6.3. Everything below came out of checking
what actually happens to a 6.6.3 install pointed at this fork — verified by
building 6.6.3, seeding it, and upgrading it. The upgrade itself is clean:
migrations are additive, every row and audio blob survives, the config file
needs no edits and the admin password still works. These are the things that
were not.

- **Fixed: deleting an API key or a dirwatch entry failed on PostgreSQL.** Two
  queries named their table in the wrong case. SQLite and MySQL fold
  identifier case so it worked on two backends out of three; Postgres does
  not, and the error aborted the whole admin save, persisting nothing. Only
  the delete path spelled the names that way, so adding and editing always
  worked — which is how it went unnoticed. Both typos are byte-identical
  upstream. A static test now holds the whole class.

- **Fixed: a large MySQL or MariaDB install could be wedged permanently by its
  first start.** Migrations ran under the five-minute client deadline meant for
  request paths, and building a search index on a calls table that holds every
  audio blob does not fit in five minutes. The client gave up and the server
  refused to start — then, because MySQL commits DDL implicitly while the
  ledger row went unwritten, every later start failed the same way with
  "Duplicate key name", until the operator wrote that row by hand. Migrations
  now run on their own connection with no deadline, and the index migration is
  tolerant of a failure rather than fatal.

- **Fixed: the import discarded every setting from an upstream database.**
  Installs older than the option split store their settings as one JSON blob,
  and the migration that converts it was already recorded as done on the
  target, so the blob arrived unread and branding, email, maxClients, pruneDays
  and the rest reverted to defaults. The admin password survived — it is read
  by exact key — which is precisely what made this look like a clean import.

- **Fixed: the import left data behind.** Talkgroup patches were never copied.
  Neither were any plugin's own tables, which is where the transcript archive
  lives after an earlier migration moved it out of the calls table — so a
  migrated install silently lost every transcript it had ever made. Listener
  history went too. All of it travels now; per-call plugin rows travel with
  `-import_calls`, since on their own they would attach old transcripts to
  unrelated new recordings.

- **Fixed: three ways the import could damage a target.** Running it from
  inside the base directory could delete the configuration out of the file it
  was reading, because the same-database check compared a typed path against a
  resolved one. A target holding API keys, downstreams or dirwatches but no
  systems read as "fresh" and was overwritten without `-import_force`. And
  resuming calls after the target's highest id silently skipped every source
  call when those ids belonged to the target's own recordings — it now checks
  whether the row at that id is the same call on both sides, and says how many
  would have been skipped.

- **Fixed: a failed import could report success.** A table missing from the
  target, a permission error or a dropped connection were all reported as
  "0 row(s)" alongside "import complete".

- **Fixed: a permanent request for downtime that would reclaim nothing.** The
  transcript migration gated on the number of calls rather than on whether the
  legacy columns held anything, so an install upgrading from a version that
  predates transcripts was asked to schedule downtime on every single start.

### Dependencies

- **Fixed: 28 known vulnerabilities on code paths the server actually
  reaches.** Dependabot alerts are switched off for the repository, so nothing
  was reporting them. The standard library accounted for 17, reached through
  ListenAndServe and the plugin tarball extractor, and included a
  name-constraint comparison bug in crypto/x509; the toolchain is now pinned to
  go1.26.9 in go.mod so a build uses it rather than whatever is installed. The
  rest were golang.org/x/net (v0.60.0), golang-jwt (v4.5.2), gorilla/websocket
  (v1.5.3) and golang.org/x/text (v0.42.0). The JWT pair is the reason this was
  worth doing promptly: both are reachable from the token check every admin
  request goes through. govulncheck now reports zero affected paths.

## Version 6.14.2

Began with one report — the server grew slower the longer it ran, and call
search eventually timed out — and ended up repairing three unrelated causes.

### Server

- **Fixed: the calls table had lost its primary key.** On the affected install
  `rdioScannerCalls` had no primary key at all, with constraint names still
  carrying the v4 rebuild's prefix, so the likeliest story is a restore that
  copied the rows and the column definitions but not the key. Every read of a
  single call by id was therefore a sequential scan of the whole table: 1m7s to
  play a call, 2m4s to forward one downstream, 1m12s for an ingest blocked
  behind them. With several scans in flight the table was read end to end
  repeatedly, which is why the whole server bogged down rather than one page.
  The schema check now notices a missing primary key and rebuilds it, and
  reports what it repaired.

- **Fixed: the in-app update applied to disk and did nothing.** Applying an
  update renamed the running binary and wrote the new one in its place, but the
  restart re-resolved its own path afterwards — on Linux that reads
  `/proc/self/exe`, which follows the inode — so it re-executed the binary that
  had just been replaced. Same PID, banner reprints, no error.

### Search Calls

- **Fixed: the transcript filters timed out.** "Without transcript" walked the
  calls table probing the plugin's rows once per call until it filled a page;
  where nearly everything is transcribed, finding a hundred calls without one
  meant examining ten thousand — around 60,600 buffer reads, which on slow
  storage is the timeout. A date range barely helped, because the cost scaled
  with calls walked rather than with the window. The scan is now bounded, and a
  page that fills early costs exactly what it did before. When a bounded scan
  stops with history still unsearched it says so: the footer reads "searched
  back to a time" with the button relabelled "Keep searching", instead of
  falsely claiming the results ended.

- **Fixed: the search asked for an order the database could not serve**, so
  paging sorted the whole table.

- **Fixed: a text search paid for the date picker's range**, and the
  time-of-day filter silently did nothing without a date while the panel showed
  it as active. It now matches that slice of every day — over the last 30 days
  when no dates are given, which the filter chip says plainly.

- **Changed: picking several talkgroups is one search, not five.** The filter
  panel no longer rebuilds every option on each click.

- **Changed: cursor paging skips the row count**, which was the most expensive
  statement in the search path and existed only to number pages that cursor
  callers never draw.

### Plugins

- Plugin frontends load on the admin page, so a plugin's own settings UI
  appears there instead of being served, listed and never run.
- Plugins can draw outside the plugin manager, register a searchable column
  that the search rail filters on — which is how the transcript filter is now
  owned by the plugin rather than hardcoded — and keep slow work off their own
  event loop.
- An admin session survives the tab it was opened in, and a token the server
  has stopped honouring is discarded rather than retried.

### Transcripts

- Pairs with transcripts 1.0.12, which records a call whose transcription
  produced only silence as an answer rather than as nothing, so those calls
  leave the "without transcript" list and it becomes a queue of calls genuinely
  worth retranscribing. Forward-only: calls recorded before 1.0.12 are not
  reclassified.
- A retranscribe is queued instead of holding the request open, completes from
  the push rather than the response, and transcription settings moved into the
  system editor.

## Version 6.14.1

The Search Calls panel rebuilt around a standing filter rail, patches you
declare yourself, bulk editing across talkgroups and units, and the database
work behind a large install staying responsive.

### Search Calls

- **Changed: the filters live down the side, not across the top.** On a desktop
  they stay visible while you read results, so a search can be narrowed without
  losing your place. Talkgroups are grouped by their system, and the systems and
  talkgroups you pick show as chips you can drop one at a time.

- **New: search a date range, several systems and several talkgroups at once.**
  Previously it was one day, one system, one talkgroup. There are presets for
  today, the last 24 hours, this week and this month, and the range you have
  chosen is written out rather than left for you to infer from two empty-looking
  fields.

- **Changed: results are drawn as one growing list** — no page numbers to click
  through, and the newest calls stay where they are as more load in.

- **New: a Live toggle keeps an open list up to date.** Calls received since
  the search ran join the top of it. It holds off while you are scrolled away
  from the top, so nothing shifts under what you are reading, and it is offered
  only where arrivals could actually appear — a newest-first list whose date
  range reaches the present.

- **New: calls on the same talkgroup within thirty seconds of each other are
  kept together.** One exchange reads as one exchange rather than being cut in
  half by unrelated traffic. Nothing is labelled or headed and nothing is
  hidden: a call moves at most eight places from where the clock would put it,
  and calls on the same talkgroup are always in order relative to each other.

### Patches

- **New: tell Rdio Scanner which talkgroups carry the same conversation.** A
  patch is a set of talkgroups on one system, defined in **Config → Patches**.
  When a transmission arrives once per talkgroup — same audio, same timestamp —
  only one call is kept. It plays once, reaches anyone listening to any of the
  patch's talkgroups, shows PATCH on the display and in search with the
  talkgroups it was actually received on, and goes downstream like any other
  patched call.

  Copies are recognised by their timestamp, independent of the duplicate
  detection settings. Where one recorder fans a
  transmission out to every member talkgroup the copies are the same recording
  and carry the same time, which is the default and needs nothing configured.
  Where separate recorders cover the members they keep their own clocks and can
  stamp the same transmission a second or two apart — so each patch has a
  **delay** saying how far apart its recorders run. Left at zero the timestamps
  must match exactly, as before.

  The talkgroups are listed in **display order**, and that order is the ranking:
  the surviving call files under the highest-listed talkgroup that actually
  received a copy, and moves up if a copy later arrives on a higher one. A
  talkgroup never shows traffic it did not carry — so a patch that usually runs
  on two channels but sometimes reaches a dispatch channel files under dispatch
  exactly when dispatch heard it, and not otherwise.

  The live display cannot get this right first time — the first copy is sent on
  the moment it lands, while the others are still in flight — so the call goes
  out at once and the display is corrected when its siblings arrive, rather than
  every listener paying a delay on every patched call for the chance that one
  follows. Downstreams get the finished article instead: a forward is an upload,
  not a record the upstream can revise later, so a patched call waits out its
  delay before being sent on.

- **New: patches export and import as CSV,** from **Tools**, alongside
  talkgroups and units. One row per patch, with the members as a list in a
  single cell because their order is the ranking. Patches match by name within
  their system rather than by id, since ids are local to an install; members the
  target system does not carry are dropped, and a patch left with fewer than two
  is skipped rather than imported inert.

### Admin panel

- **Changed: the admin panel is a full-width app rather than a column down the
  middle of the screen.** Config sections are top-level tabs instead of
  accordions inside accordions, the header and tabs stay put while the content
  scrolls, and the landing page is a dashboard. Systems are edited in two panes
  — the list beside the editor — with Settings, Talkgroups and Units as tabs
  that stay put as you move between systems. Phones get a layout of their own
  rather than a squeezed copy of the desktop one.

- **New: a Restart button in the header.** Plugins load once at startup, so
  installing, updating, enabling or disabling one only takes effect on the next
  start. The panel said so and left you to do it by hand; now it can do it,
  waits for the server to come back, and reloads.

- **Changed: uninstalling a plugin asks once, with named buttons.** It used to
  ask twice through browser prompts, the second answering "delete this
  plugin's data?" with OK and Cancel — where Cancel meant keep the data and
  carry on uninstalling. The buttons now say Keep data and Remove data.

- **Fixed:** the dashboard's counters and charts follow the selected time
  range, the hour they are currently in is no longer missing from every total,
  and a one-hour view is drawn in five-minute steps instead of a single point.

- **Fixed:** switching between systems no longer throws you back to the
  Settings tab, and no longer leaves the editor pointed at the previous
  system's talkgroup — where edits, Delete and Blacklist all acted on the wrong
  system.

- **Fixed:** the header no longer squashes the title on a phone. Restart shows
  as its icon alone at phone widths, the way Logout already did, and below
  440px the version gives way as well, so the name reads in full instead of
  "Rdio Scann…".

- **Fixed:** the statistics dashboard no longer scrolls sideways on a phone
  with nothing out there to see. The "This Month" tile asked for an icon the
  bundled font does not carry, and a missing icon renders as its own name —
  336px of invisible text, pushing the page. The dashboard's tables now scroll
  within themselves rather than shoving the page along with them.

- **New: edit or delete talkgroups and units in bulk.** Ctrl-click (cmd on a
  Mac) picks several, shift-click takes a range, and Select all takes whatever
  the search matched. Group, tag, LED colours, delay and alert tone can then be
  set across the lot at once, and the whole selection deleted together. A field
  the selection does not already agree on shows empty until you set it, rather
  than claiming one row's value stands for all of them.

- **New: a CSV import asks whether to keep or replace what it matches.**
  Importing always overwrote an id it recognised — right for a round trip
  through a spreadsheet, wrong for a broad list dropped on top of talkgroups
  tuned by hand. The choice is now yours, offered with the counts before
  anything changes. **Keep matching** imports only the ids that are new;
  **Replace matching** is the old behaviour.

- **Changed: the import preview shows every row, not the first hundred,** and
  says what each one would do — New, Replaces, or No system. The counts along
  the top double as a filter, so in a file of thousands you can see exactly what
  would be overwritten, or jump straight to the rows naming a system you do not
  have.

- **Fixed:** talkgroups can be reordered by dragging again, and Sort by ID
  works again. Building the per-user view of the systems list reordered the
  live configuration behind it, so the admin panel was editing a list that had
  already been rearranged underneath it.

### LED colours

- **New: twelve LED colours instead of eight,** and an optional second colour
  per system or talkgroup that renders as a two-piece lightbar, with a wig-wag
  flash if you want it. Existing colours are untouched, and anything using a
  new colour falls back to the nearest original when read by an older client.
  The Android app renders the same lightbar.

### Server

- **Changed:** building from source now requires Go 1.25 or newer.

- **Fixed: Ctrl+C stops the server.** Shutdown walks the plugins one at a time
  and each may take up to ten seconds, so a server with a few plugins loaded
  could sit there for a minute looking like it had ignored the signal — and a
  second Ctrl+C did nothing, because nothing was listening for it any more.
  Cleanup is now bounded, a second signal exits immediately, and a shutdown
  that overruns says which step it was on.

- **Fixed: the statistics page no longer times out on a large database.** The
  dashboard serves the last snapshot and rebuilds in the background instead of
  making the request wait, and where the database can group the counts itself,
  it does.

- **Fixed: a busy plugin no longer starves its own HTTP routes.** Everything a
  plugin does shares one event loop, so slow work in it could stall the
  plugin's own endpoints until they timed out. Slow work is now reported with
  the name of what was doing it, plugin database reads are bounded, and a
  request to a plugin that is too far behind is refused promptly rather than
  held.

- **Fixed:** plugins now load on MySQL and MariaDB. Reading the plugin registry
  failed on those backends, so no plugin ever started.

- **Fixed: a slow database no longer stops the server accepting listeners.**
  Every log line was written to the database on the caller's own goroutine, and
  accepting a connection logs two of them — so when the database stopped
  answering promptly, the connect path sat in an INSERT and the web app would
  not load. Log rows are now queued and written by one writer; if it falls far
  enough behind, rows are shed and the number lost is reported. The process log
  is written first and is unaffected.

- **Fixed:** a plugin looking up a call by system, talkgroup and time now gets
  an error after ten seconds rather than waiting indefinitely for a free
  database connection. That wait was unbounded, and because it runs on the
  plugin's single event loop, one lookup could hold everything else that plugin
  does — measured at over two minutes on a saturated database.

- **Fixed: the statistics dashboard no longer stalls everything else.** Its
  rebuild fired a dozen full-table queries at once, taking most of the
  connection pool with them, so calls being recorded and pages being loaded
  queued behind it — a ten-second insert and a failed admin request, on a
  database that was otherwise fine. The rebuild now runs one query at a time in
  the background and slows its own schedule if it is expensive, so it can no
  longer crowd out a request.

- **Changed: calls are indexed for the new search.** A filtered search reads a
  range straight out of the index instead of walking the calls table, and on
  PostgreSQL the unfiltered total is estimated rather than counted, which is
  where a large database used to spend seconds. The migration builds the index
  once at startup.

- **Changed: a slow query is now logged with the statement that was slow** and
  with what the connection pool was doing at the time — how many connections
  were in use and how long anything had been waiting for one. A slow-query line
  on its own could not tell a slow statement apart from a healthy statement
  stuck behind something else.

---

## Version 6.14.0


### Transcription has moved into a plugin

**Read this before upgrading if you use transcription.**

Call transcription is no longer part of the server. It is now the Transcripts
plugin, installed from the plugin repository. Everything it did, it still does —
the same providers, the same multi-key rotation and rate limiting, the same
transcript forwarding between servers — and the scanner looks exactly as it did
before, because the plugin puts transcripts back where they have always been.

**What happens when you upgrade:**

- Your transcripts, your settings and your API keys are **migrated
  automatically** into the plugin's own tables. Nothing is thrown away.
- The migration verifies it copied everything before touching the originals. If
  the counts do not match it stops, leaves your data exactly as it was, and
  retries on the next start.
- If transcription was switched on, the server **installs and enables the
  Transcripts plugin for you** on first boot and carries your settings across.
- If the server cannot reach the internet at that moment, nothing is lost. Your
  settings stay put, a message explains what happened, and it tries again next
  time — or install the plugin yourself from **Plugins** in the admin panel.

**What changes for you:**

- Transcription settings move from **Config → Options** to **Plugins →
  Transcripts**.
- The per-system and per-talkgroup transcribe switches move to the plugin. They
  default to on, so transcription keeps working as before.
- Transcript forwarding between two servers now needs the plugin installed on
  **both** ends.
- The old `transcript` columns are left in place, unused. Dropping them rewrites
  the calls table, which takes a long time on a large database, so it is not
  done automatically — start the server with `-drop_legacy_columns` when you can
  afford the downtime and want the space back. Below ten thousand calls it is
  quick enough that it happens on its own.

Nothing changes in the Android app.

### Plugins

- **New: plugin support.** Rdio Scanner can now be extended without being
  rebuilt. Plugins are browsed and installed from the admin panel, live in a
  `plugins` folder beside the server, and load at startup.

  Plugins live in their own repository at
  [AkumasCoffin/rdio-scanner-plugins](https://github.com/AkumasCoffin/rdio-scanner-plugins);
  none ship with the server. The admin panel lists every branch of a
  repository, not just the mainline, so in-progress plugins can be installed
  deliberately — with a warning that says so. Users can add their own
  repositories, which carry a warning of their own: a plugin runs with full
  access to the server and to every browser viewing it.

  Plugins can be **enabled and disabled**, not only installed and removed.
  Uninstalling keeps a plugin's settings and data, so reinstalling restores
  everything as it was; deleting them is a separate, explicit action.

  Each plugin declares its configuration in its manifest and the admin panel
  generates the form, so a plugin gets a proper settings UI without shipping
  any. Each plugin also gets **its own database tables**, created on install
  and namespaced to it — a plugin can read and write its own tables and
  nothing else.

  Backend plugin code is JavaScript, run in-process. That is what makes one
  plugin work on every platform Rdio Scanner supports, from a Raspberry Pi to
  a Windows server, with nothing to compile. Plugins can react to calls, run
  scheduled work, make HTTP requests, serve their own HTTP endpoints, add
  their own websocket messages, and contribute fields that the existing call
  display and search pick up automatically.

  Frontend plugin code is plain JavaScript loaded at runtime. A plugin can add
  to existing screens or register a whole new view of its own with its own
  navigation entry, and bundle its own libraries and stylesheets — enough to
  build something like a live map fed by another service, without rebuilding
  the webapp.

  See the [plugin documentation](https://github.com/AkumasCoffin/rdio-scanner-plugins)
  for how to write one.

---

## Version 6.13.5

Audio playback on iOS, and the talkgroup selector layouts from 6.13.4 brought
across to Android.

### Webapp

- **Fixed: no audio on iOS.** Calls were silent on an iPhone running iOS 27.0
  while the same server played normally on iOS 26.5.2 — keypad beeps worked,
  the call arrived, the transcript rendered, but nothing played.

  WebKit decodes PCM itself and hands AAC to the operating system codec, and on
  iOS 27.0 that codec is unreachable from Web Audio: `decodeAudioData()`
  rejects AAC with `EncodingError: Decoding failed` at every sample rate and in
  every container, while the identical file plays through the media stack (it
  opens fine in Files). Since keypad beeps are synthesized rather than decoded,
  they kept working, which is what made this look like a format problem rather
  than a decoder one.

  Playback now falls back to an `<audio>` element — the media stack rather than
  Web Audio — whenever a decode fails. Nothing changes for browsers that decode
  normally, and because the fix is client-side it applies to calls already
  stored, not just newly ingested ones.

  Two details the fallback depends on. iOS grants autoplay permission per media
  element rather than per page, so one element is created and unlocked during
  the same user gesture that starts the audio contexts and then reused for
  every call; building one per call left them unplayable. And a `play()`
  rejection is not treated as fatal, because on a live feed the common one is
  an `AbortError` from the previous call's load being replaced — transient
  rejections retry once the element reports it has data, and only a second
  failure skips the call.

- Audio decode failures are logged with the call id and the rejected audio
  type. The playback path already skipped an undecodable call so the feed kept
  moving, but it said nothing, making a browser-specific decode failure
  indistinguishable from "audio is broken".

### Server

- **Converted audio is no longer a fragmented MP4.** Conversion piped ffmpeg's
  output through stdout, and since MP4 has to seek backwards to write its
  sample index, piping forced `-movflags frag_keyframe+empty_moov` — producing
  a `moov` that declares zero samples with the real index in a trailing `moof`.
  ffmpeg now writes to a seekable temp file and emits an ordinary MP4, which is
  both marginally smaller and more widely compatible.

  Found while investigating the iOS silence. It turned out not to be the cause
  — iOS 27 rejects plain and fragmented MP4 alike — but a fragmented file is
  the more fragile thing to be storing, so the change stands on its own.

### Android

- **Grouped talkgroup selector.** The app now honours the Sort By Groups and
  Sort By Tags options added for the webapp in 6.13.4, laying the selector out
  in sections keyed by the configured Groups or Tags map instead of a flat
  per-system list. Sections carry the same tri-state checkbox, expansion and
  active-count treatment as system cards, and toggling a whole section is a
  single update. Ordering and skip rules mirror the webapp so both clients lay
  out the same config identically. Presentational only — the livefeed sent to
  the server is unchanged.

## Version 6.13.4

Talkgroup selector layouts and a conditional transcript panel, contributed by
[@s3m1s0n1c](https://github.com/s3m1s0n1c) in
[#4](https://github.com/AkumasCoffin/rdio-scanner/pull/4).

### Webapp

- **Sort By Groups.** Lays the talkgroup selector out in sections keyed by the
  configured Groups map instead of a flat list, with a control to toggle a whole
  section on or off at once.
- **Sort By Tags.** The same, keyed by Tags. Mutually exclusive with Sort By
  Groups — switching one on turns the other off, and turning either off returns
  the selector to the ungrouped list.
- **The live transcript panel is hidden when transcription is disabled**, rather
  than sitting empty on the main screen. The client also stops polling for
  transcripts that are never coming.

### Server

- Both selector options are persisted as ordinary per-option rows
  (`option.sortByGroups`, `option.sortByTags`) and published in the client
  config, so no schema change or migration is involved — an existing database
  with no row falls back to the default.

### Build

- Raised the Angular initial-bundle budget (warning 1700kb, error 1800kb). The
  new selector layouts pushed the bundle 52 bytes past the previous hard limit
  of 1600kb, which failed the production build outright; the warning and error
  thresholds are now separated so there is runway to warn before breaking.

## Version 6.13.3

Reliability work driven by two field reports: a server that had to be restarted
every 24 hours or it stopped processing calls, and admin saves that failed with
an HTTP 500 and lost the changes.

### Server

- **Built-in SQLite → PostgreSQL/MySQL migration.** There was no supported way
  to move off SQLite: `config-get` / `config-set` copy only what the admin UI
  exposes, over HTTP, against a running server, and nothing at all moved the
  call history — so switching backends silently meant starting over with an
  empty database. `-import_sqlite <file>` migrates the configuration;
  `-import_calls` additionally copies recorded calls, kept opt-in because that
  table holds every audio blob. Configuration tables are replaced inside one
  transaction (so a failure leaves the target untouched, and `-import_force` is
  required to overwrite a target that already has systems); calls are appended
  and resume after the highest id already present, preserving call ids so share
  links keep working. Timestamps are re-parsed and booleans converted, since
  SQLite stores the former as text in its own layout and the latter as 0/1
  integers — both of which PostgreSQL rejects outright. (Scope corrected later: as
  shipped here it left patches, listener history and every plugin's tables
  behind. See Unreleased.)

- **Fixed: one unresponsive listener could wedge the whole server.** Calls
  stopped being broadcast *and* stopped being ingested, while the admin page
  kept showing the last known listener count — so the process looked healthy.
  `Clients.EmitCall` did a blocking channel send while holding the clients read
  lock, and a per-client writer goroutine that exits on a write error (a
  half-open socket reaching its 10s write deadline is enough) left its 8192-deep
  send buffer with no consumer. Once that buffer filled, the emit path blocked
  forever holding the read lock, which stopped `Clients.Remove` from ever taking
  the write lock to reap the dead client; the shared emit dispatcher wedged and
  the single ingest goroutine blocked behind it. All sends to clients are now
  non-blocking and drop for a client that can't keep up, the writer goroutine
  marks itself closed and drains its buffer on exit, and dropped counts are
  reported once on disconnect. This was the 24-hour restart.
- **Fixed: a leaked database connection could stall every query in the
  process.** `Systems.Read` returned early from inside an open cursor when
  reading a system's talkgroups or units failed, and a leaked `*sql.Rows` holds
  its pooled connection permanently. Twenty-five of those exhausted the pool,
  and with no query timeouts anywhere every subsequent database call blocked
  indefinitely instead of failing — a second, independent route to the same
  "calls stop, server stays up" symptom. The remaining 30 query sites were
  audited for the same pattern.
- **Fixed: one bad section wiped an entire admin save.** The per-section writes
  run in a single transaction, and a failure used to be recorded and stepped
  over — leaving the rest to run against a transaction PostgreSQL had already
  aborted, so every later section returned `current transaction is aborted` and
  the real cause was buried among seven decoys. The first error now aborts the
  transaction (which rolled back regardless, so no atomicity is lost) and the
  reported error names the actual failure.
- **Fixed: options were not reloaded after a failed save.** Every other section
  was re-read from the database once the transaction closed; options was written
  but never re-read. Since the in-memory struct is updated before the write, a
  rolled-back save left the server running on settings that had never been
  persisted — they appeared to take effect, then vanished on the next restart.
- **PostgreSQL sequences are realigned at startup.** Keys are `serial`, but an
  insert that carries an explicit key does not advance the sequence, and
  restoring a dump taken from SQLite or MySQL does that for every row at once.
  The next sequence-assigned insert then collides with an existing row, which on
  PostgreSQL also aborts the surrounding transaction — one collision during a
  configuration save took every section down with it. Each sequence is now
  realigned with its table's maximum key at boot: one indexed `max()` per table,
  idempotent, and it self-heals databases that are already skewed.
- **Writes are bounded by a timeout.** Nothing used a context, so a database
  that accepted a statement and never answered, or a pool with no free
  connection, blocked the caller forever. Writes now run under a 5 minute
  deadline, with `statement_timeout` set on the PostgreSQL connection and
  `readTimeout` for MySQL/MariaDB.
- **Fixed: a hung ffmpeg stopped ingest permanently.** Audio conversion ran with
  no deadline, synchronously on the single ingest goroutine, so one malformed or
  truncated upload could stop every subsequent call from being processed until
  the process was restarted. Conversions are now capped at 1 minute and the
  startup capability probe at 10 seconds. On timeout the call keeps its original
  audio and is still ingested.
- **Fixed: long log lines were silently discarded on PostgreSQL.**
  `rdioScannerLogs.message` is `varchar(255)`, PostgreSQL rejects an over-long
  value rather than truncating it, and the error was discarded — so the longest
  messages, which are the diagnostic ones, were exactly the ones that never
  reached the log table. The line explaining a failed configuration save is 763
  characters. Messages are now clipped to the column width (counting characters,
  not bytes) with the full text still going to the process log. SQLite ignores
  the declared width and MySQL truncates silently, which is why this only ever
  showed up on PostgreSQL.
- **Log inserts no longer serialize every logging goroutine.** `LogEvent` held a
  global mutex across its database insert, so a slow insert stalled unrelated
  goroutines rather than just its own caller. The mutex now covers only the
  ordered writes to the process logger.
- **A missing ffmpeg is now reported properly.** It was announced by a single
  lazily-emitted log line, fired once per process at whatever moment the first
  convertible call arrived, so an admin who wasn't watching the log right then
  never learned why audio was never converted. It is now reported at startup
  next to the boot banner, and the message names the command to install ffmpeg
  on that host — resolved from the platform, and on Linux from `/etc/os-release`
  so a derivative distribution gets its family's package manager.

### Webapp

- **The Audio Conversion setting says when ffmpeg is missing**, with the install
  command for the server's platform. Shown only when conversion is switched on —
  "Disabled" with no ffmpeg is a consistent state — and never shown against a
  server too old to report it.

### Documentation

- ffmpeg is documented as an optional dependency with per-platform install
  commands, and the FAQ covers what needs it, the Windows `winget` case, and
  diagnosing a PostgreSQL sequence that has fallen behind its table.

## Version 6.13.2

Hotfix for an Android startup crash introduced with the queue-delay readout.

### Android

- **Fixed: app crashed immediately on launch.** `CallPlayer` started its per-second delay/auto-jump ticker from an `init` block declared above the `ExoPlayer` field. Kotlin runs initializers in declaration order, and because the ticker launches on `Dispatchers.Main.immediate` — which skips dispatch when already on the main thread — the loop body ran inline inside the constructor and read `player.mediaItemCount` while `player` was still null. The resulting `NullPointerException` propagated out of `RdioApplication.onCreate`, killing the process before `MainActivity` started, so every launch attempt crashed. The ticker now initializes after the player.

## Version 6.12.0

Live-feed queue-delay readout and an optional auto-jump catch-up. The LCD now shows how far behind live you are and can automatically trim a runaway backlog back down to a buffer you choose.

### Webapp

- **Queue delay on the LCD.** Under the queue counter, the display now shows `Delay: m:ss` — how far behind live the listener is, computed as the combined length of every queued call plus the remaining time of the call playing now. Call lengths are measured by decoding each queued call's audio once (cached, bounded) so the figure is the real audio duration, not an estimate.
- **Counts down in real time.** The delay re-emits on every playback tick, so it ticks down ~1s at a time as calls play and stays continuous across call boundaries (the queue shrinks by a call's length at the same instant the next call's remaining time replaces it). A burst of calls bumps it up instantly, then it counts back down.
- **AUTO JUMP toggle.** Optional, persisted per browser. When on, once the delay crosses the threshold the oldest queued calls are dropped until the delay is back under it — keeping a buffer rather than skipping straight to live. Restarts playback if the trim happens while nothing is playing.
- **Adjustable threshold (1–10 min)** via a `JUMP AT` slider on the LCD (persisted). The slider dims when auto-jump is off.
- **Jump indicator.** When auto-jump sheds time, the LCD instantly shows the new delay and flashes the amount removed (`-m:ss`) for a few seconds; rapid successive trims accumulate into a single running total instead of flickering.
- **Hold suspends auto-jump.** While Hold System or Hold TG is active, auto-jump is suspended (so it won't pull you off a conversation you're holding) and the AUTO JUMP button turns yellow. It resumes on the next call once the hold is released.

## Version 6.11.0

Multi-provider transcription and cross-instance transcript reliability. The existing Groq integration is now one of three selectable backends; OpenAI and self-hosted Whisper join the lineup. Each provider has independent stored credentials, so switching the active backend in the admin UI doesn't lose previously-entered URLs, keys, or model names. The cross-instance transcript-forwarding path (introduced in 6.10.3) gains a working dedup mechanism, head-of-line release for the wait-for-transcript pre-queue, a server-side fallback timer for upstream-failures, and a number of UX fixes around playback ordering. Iterated through ten prerelease betas in production against a live bidirectional two-server setup before this release.

### Server

- **`TranscriptionProvider` admin setting** picks the active backend. Three values: `groq` (default — existing behaviour preserved), `openai` (OpenAI's hosted Whisper), `whisper-selfhosted` (any self-hosted OpenAI-compatible Whisper server — whisper.cpp, openai-whisper-server, fedirz/faster-whisper-server, LocalAI, etc.).
- **Per-provider configuration is stored independently** in dedicated Options fields. Switching the active provider preserves the inactive ones' URLs/keys/models. Pre-upgrade Groq config is preserved automatically — the existing `transcriptionBaseUrl` / `transcriptionApiKey` / `transcriptionModel` columns are repurposed as Groq's slots.
- **`Options.ActiveTranscriptionConfig()`** resolves the (URL, model, key, provider) tuple at request time, filling in provider-specific defaults when the corresponding field is empty.
- **API key is optional for self-hosted providers.** When the active provider is self-hosted and the configured key is empty, the `Authorization: Bearer` header is omitted from outgoing requests and the rate-limit machinery uses a single `(anonymous)` slot.
- **Provider-aware `Enabled()` gate.** Hosted providers need a key; self-hosted providers need a Base URL (since there's no default). `TranscriptionEnabled` still gates everything globally.
- **Multi-key rotation stays Groq-only.** The existing comma/whitespace/newline-split key ring applies to the Groq slot. Other providers use a single-key field for v1.
- **`Options.FromMap` auto-strips `/audio/transcriptions`** and trailing slashes from any pasted transcription base-URL. Pasting the full request URL into the admin form no longer produces a doubled path.
- **Prompt truncation is provider-conditional.** The 896-character hard cap only applies when the active provider is Groq (Groq's API rejects longer prompts). OpenAI and self-hosted providers receive the prompt verbatim.

### Cross-instance transcript-forwarding reliability

- **`UpdateTranscriptIfEmpty`** breaks the chain-forwarding loop that previously formed in cyclic downstream topologies (server A is B's downstream **and** B is A's downstream). Mirrors `CheckDuplicate` for calls: if the call already has a transcript, treat the incoming push as a duplicate — skip the broadcast and skip the chain-forward. First-arrived wins.
- **`PendingTranscripts` cache** holds early-arriving transcript pushes for up to 5 minutes when the matching call hasn't been stored yet. `IngestCall` checks the cache after `WriteCall` and applies any held transcript. A race-window close in `CallTranscriptHandler` re-checks the DB after `Store` for the microsecond gap where a call could land between the first lookup and the cache write.
- **`FallbackTranscripts` server-side timer** kicks in when an upstream marks a call with `transcriptPending=1` but its own Whisper run silently fails (rate-limit, network error, all keys paused). After 2 minutes without a transcript-forward push, the local server refetches the call from DB and runs Whisper itself. Result reaches listeners through the existing chain — no calls left permanently untranscribed because an upstream silently failed.
- **`transcriptPending=1` form field on outgoing call-uploads** is now only set when this server is *actually* going to attempt transcription (system + talkgroup `Transcribe` on, transcriber enabled, audio passes the same size predicate `TranscribeCallAsync` uses). Stops downstreams from waiting for transcripts that were never going to be produced.

### Playback ordering

- **Webapp pre-queue (`pendingTranscriptCalls`)** is now an ordered array with head-of-line release via `drainPendingHead()`. Calls behind a not-yet-ready head wait until that head's transcript lands (or its timeout fires), preserving arrival order end-to-end. Replaces the Map-based release-in-transcript-arrival-order implementation that scrambled call playback.
- **Pre-queue routes all calls** (including those that arrived already-transcribed via upstream-forward + server-side cache hit) when `WaitForTranscript` is enabled. Pre-transcribed calls enter the array marked `ready: true`; the drain still preserves head-of-line ordering.
- **Wait-for-transcript timeout** bumped to 20 s. Late-arriving transcripts (after the timeout) still get spliced into the already-played call via `applyLateTranscript`, so no transcript is ever lost — just appears retroactively when it missed the window.
- **Server-side emit dispatchers** for `EmitCallToClients` and `EmitCallToDownstreams` now drain dedicated buffered channels in strict FIFO. Replaces the goroutine-per-emit pattern that had a microsecond reorder window between concurrent calls.
- **`Delayer.Start()` catchup** sorts the pending map by timestamp before iterating, so restart catchup re-emits elapsed delayed calls chronologically instead of in Go's randomized map-iteration order.
- **`Delayer` only delays listeners, not downstreams.** Forwarded calls reach downstreams at near-real-time regardless of local listener-delay config. `EmitCall` split into `EmitCallToDownstreams` + `EmitCallToClients`; the Delayer only fires the client path.

### Logs

Full transcript lifecycle is visible:

```
transcript push received: [Richad] system=X talkgroup=Y dateTime=Z
transcript deferred (holding for incoming call): [Richad] ...
newcall: [Richad] ... success
call from upstream with pending transcript: ... id=N
transcript applied from pending: [Richad] ... id=N (X chars)
local transcription skipped: ... id=N (deferred to upstream)
transcript received: [Richad] ... id=N (X chars)
transcript push duplicate: [Richad] ... id=N (call already has a transcript, rejected)
transcript push auth failed: ... key=…aBcD
fallback transcription scheduled: id=N (will run local Whisper in 2m0s if upstream transcript hasn't arrived)
fallback transcription firing: id=N (upstream transcript never arrived, running local Whisper)
fallback transcription cancelled: id=N (transcript arrived from upstream)
downstream URL does not support transcript-forward
downstream URL supports transcript-forward
```

### Webapp UX

- **Provider selector** in Admin → Options → Call Transcription is a segmented `mat-button-toggle-group` with the three provider options across the top. Selected provider is visible at a glance, single click to switch.
- **Per-provider config block** below the selector uses `[ngSwitch]` on the current provider — shows only the active provider's URL, API key, and model fields. Inactive providers' values stay in the form state (and on the server).
- **Free-text model inputs** for all three providers, with a filterable **autocomplete preset dropdown** that suggests common model identifiers (`whisper-large-v3-turbo`, `whisper-1`, the `Systran/faster-whisper-*` set, etc.). Substring filter narrows the list as the user types. Powered by `MatAutocompleteModule`.
- **Provider-aware prompt-counter hint.** Shows "X / 896" with red-overflow styling only when Groq is active; other providers show just "X" and a note that no length cap is enforced.
- **Shared settings** (Language, Prompt, MaxPerMinute, MinAudioBytes) sit once below the per-provider block.

### Backwards compatibility

- Existing installs default to `groq` and keep their existing transcription configuration — zero behavioural change for single-server deployments not using cross-instance forwarding.
- Wire format (`/api/call-upload`, `/api/call-transcript`, `/api/capabilities`) is unchanged from 6.10.3.
- Downstreams running stock chuot/rdio-scanner or older 6.10.x builds continue to interoperate; the capability probe negotiates feature support automatically.



UX polish on the per-provider model fields in Admin → Options.

### Webapp

- Each provider's model field gains a **filterable autocomplete dropdown** powered by `MatAutocompleteModule`. The fields stay plain-text inputs — users can still type anything their backend accepts — but a list of common preset model identifiers drops down below the field for quick selection.
- Preset lists per provider:
  - **Groq:** `whisper-large-v3-turbo`, `whisper-large-v3`.
  - **Whisper (OpenAI):** `whisper-1`.
  - **Whisper (self-hosted):** `whisper-1`, the four `whisper-*` size variants (large-v3-turbo, large-v3, large-v2, medium, small, base, tiny), and the parallel `Systran/faster-whisper-*` set for faster-whisper-server users.
- Typing into the field filters the dropdown by case-insensitive substring match — useful for the longer self-hosted list.
- Added `MatAutocompleteModule` to the shared material module.

## Version 6.10.3

Cross-instance transcript forwarding. Server-only feature; the webapp and Android client ride the version bump. Fully backwards compatible with the original [chuot/rdio-scanner](https://github.com/chuot/rdio-scanner) repo — wire format unchanged, downstreams running stock or older builds behave identically (they just don't receive forwarded transcripts, and they don't need to). Iterated through nine prerelease betas in production against a live two-server setup before this release.

### Server

- **Push completed transcripts to downstream instances.** When this server finishes transcribing a call, the transcript is automatically forwarded to any configured downstream that supports the new feature. Two new HTTP endpoints:
  - `GET /api/capabilities` — advertises `{"features":["transcript-forward"]}`. Used by upstreams to detect support; legacy servers return 404 and are silently skipped.
  - `POST /api/call-transcript` — receives `{key, system, talkgroup, dateTime, transcript}`, validates the API key with the same `Apikeys.HasAccess` check used by `/api/call-upload`, looks up the matching call by a ±500 ms `(system, talkgroup, dateTime)` window, persists the transcript via `UpdateTranscript`, and broadcasts to live WebSocket listeners via the existing `EmitTranscript` path.
- **Per-downstream capability cache.** Each `Downstream` probes its target's `/api/capabilities` and caches the result with a 1-hour TTL. Lets a server upgraded mid-session start receiving pushes within an hour without a restart. State transitions log once (Unknown→No, Unknown→Yes, Yes→No, No→Yes) so the log isn't spammed for legacy downstreams.
- **Suppress double-transcription across the forwarding hop.** When the upstream is going to transcribe, the call-upload includes a `transcriptPending=1` form field. The downstream parses it and skips its own `TranscribeCallAsync` for that call — only the upstream runs Whisper; the result is pushed via `/api/call-transcript`. The field is only set when transcription is *actually* going to be attempted (system+talkgroup opted in, key configured, audio passes the same `<= 44` byte and `TranscriptionMinAudioBytes` predicates Whisper would use), so downstreams aren't told to wait for transcripts that will never come.
- **Order-independent receive via in-memory pending-transcripts cache.** On servers where Whisper finishes before the call upload completes, the transcript push (small JSON) often beats the call upload (large multipart) on the wire. The receiver now holds early-arriving pushes in an in-memory map keyed by `(system, talkgroup, dateTime)` with a 5-minute TTL and a 1000-entry cap (lazy prune on every Store, oldest dropped if still over cap). `IngestCall` checks the cache after `WriteCall` and applies any held transcript immediately. A race-window close in `CallTranscriptHandler` re-checks the DB after Store to catch the microsecond gap where a call arrived between the first lookup and the Store.
- **Chain forwarding (A → B → C).** When a server receives a transcript from upstream (synchronously, or from the pending cache), it now also forwards it to its own downstreams. Multi-hop setups where a middle server isn't transcribing locally propagate transcripts correctly.
- **Delayer now only delays listeners, not downstreams.** `Controller.EmitCall` split into `EmitCallToDownstreams` + `EmitCallToClients`. The Delayer fires only the client path; `IngestCall` fires the downstream forward synchronously before handing the call to the Delayer. Forwarded calls reach downstreams at near-real-time regardless of local listener-delay config. Original `EmitCall` is kept as a thin wrapper for compatibility.

### Logs

Full lifecycle of a forwarded call is visible:

- `transcript push received: [Richard] system=X talkgroup=Y dateTime=Z` — handler received a request
- `transcript push auth failed: ... key=…aBcD` — bad API key (last four chars shown so you can identify the misconfigured upstream)
- `transcript deferred (holding for incoming call): [Richard] ...` — push arrived before the call; held in cache
- `transcript applied from pending: [Richard] ... id=N (X chars)` — held transcript applied when the call landed
- `transcript applied (race-window close): [Richard] ... id=N (X chars)` — race-close caught the call appearing during Store
- `transcript received: [Richard] ... id=N (X chars)` — synchronous apply (call already in DB)
- `call from upstream with pending transcript: ... id=N (awaiting /api/call-transcript push)` — call arrived tagged `transcriptPending=1`
- `local transcription skipped: ... id=N (deferred to upstream)` — local Whisper bypassed for this call
- `downstream URL does not support transcript-forward` / `... supports transcript-forward` — fires once per state transition

### Backwards compatibility

- `/api/call-upload` and every existing endpoint are untouched
- Original repo downstreams: capability probe returns 404 → marked unsupported → silently skipped, no log spam after the first transition
- Original repo upstreams: never set `transcriptPending=1` → receivers transcribe locally as before
- All-original-repo deployments: zero behavioural change

## Version 6.10.2

Android-focused patch on top of 6.10.1, resolving the persistent "WS drops in the background" issue on Samsung Android 16. Server and webapp have no functional changes; they ride the version bump so the whole stack stays at a single number.

### Android

- **Battery-optimization exemption prompt + permission-gated background mode.** Mirrors the POST_NOTIFICATIONS pattern: at first launch the app fires `Settings.ACTION_REQUEST_IGNORE_BATTERY_OPTIMIZATIONS`, which pops a real OS dialog asking the user to allow the app to ignore battery optimization. The ask happens exactly once per install (tracked in DataStore); the user re-grants or revokes from Settings > Apps > Rdio Scanner > Battery from then on. All background-mode machinery — the foreground service promotion, the WifiLock / partial WakeLock pair, and the TCP-keepalive sockets — is gated on `PowerManager.isIgnoringBatteryOptimizations()` at runtime, so when the user denies (or revokes) the exemption the app simply runs as a foreground-only app instead of fighting the OEM power-restriction layer. No in-app UI changes; the system permission is the only knob.
- **Foreground-service promotion moved to a Composable `LaunchedEffect`.** Earlier `combine(state, isPlaying)` observer fired from `Dispatchers.Main.immediate` and threw `ForegroundServiceStartNotAllowedException` on every WS-state change after the activity backgrounded (Android 12+ refuses `startForeground` from a background coroutine). New design dispatches `ACTION_ENTER_FG` / `ACTION_EXIT_FG` via `ContextCompat.startForegroundService` from inside `RdioApp()`'s `LaunchedEffect`, which only runs while the composable is composing — a state the activity guarantees is TOP. The `AudioService.onStartCommand` handler does the actual `startForeground` call, well inside the 5-second post-`startForegroundService` exemption window.
- **Kernel-level TCP keepalive on every WS socket.** New `KeepAliveSocketFactory` plugged into OkHttp sets `SO_KEEPALIVE=true` plus `TCP_KEEPIDLE=30s`, `TCP_KEEPINTVL=10s`, `TCP_KEEPCNT=3` via reflection on `java.net.Socket` (not subject to the Android hidden-API restriction). The Linux network stack sends keepalive probes itself, on its own clock, so the path stays warm even when OkHttp's `pingInterval` scheduler is deferred under light-Doze. App-level `pingInterval` shortened from 30s → 15s as a second layer; both well under Cloudflare's 100s idle ceiling.
- **WifiLock (high-perf) + partial WakeLock.** Acquired in `RdioClient.connect`, released in `disconnect`, owned by `NetworkMonitor`. WiFi lock prevents the radio from power-saving between DTIM intervals; partial wake lock keeps OkHttp's ping scheduler firing on time during light-Doze maintenance windows. Both acquisitions no-op when the battery-opt exemption isn't granted, so battery isn't drained chasing a foreground state the OEM will defeat anyway.
- **Verbose diagnostic logging** at every step of the FG promotion path (`RdioNav`, `AudioService`, `NetworkMonitor`, `KeepAliveSocketFactory`) so future "still broken" reports can be triaged from a single logcat capture.
- **Version label on the Connect screen** (`v6.10.2 · debug` when applicable) sourced from `BuildConfig.VERSION_NAME`, so QA can confirm at a glance which build is loaded.

## Version 6.10.1

Android-focused patch on top of 6.10.0. Three independent fixes covering text rendering on the LCD/history/search surfaces and the post-background reconnect path. Server and webapp have no functional changes; they ride the version bump so the stack stays at a single number.

### Android

- **Stop truncating talkgroup names and transcripts.** Five sites were silently ellipsizing strings — the LCD's big talkgroup-name row (was `maxLines = 1` + fixed `height(32.dp)`), the live transcript panel (`maxLines = 4`), the history table's Name column (single-line via `LcdText` default), the per-row transcript snippet under each history row (`maxLines = 2`), and the search-screen transcript line (`maxLines = 4`). `LcdText` and `HistoryCell` now take a `maxLines` parameter (defaults preserved at 1 for tidy column rows); the talkgroup-name row uses `heightIn(min = 32.dp)` so it grows downward and the rows below reflow cleanly.
- **Fix DNS race on resume-from-background.** Symptom: "UNABLE TO RESOLVE HOST" on the Connect screen after returning to the app, requiring a manual tap to reconnect. Root cause: `ON_RESUME` fires `connectWithSavedCredentials` immediately, but on many devices the Wi-Fi/cell radios are still being restored — OkHttp's DNS lookup races the resolver and throws `UnknownHostException` before the new nameservers are picked up. The exponential backoff (1s → 30s plateau) then drifts to 30s waits while the user gives up. New `NetworkMonitor` wraps `ConnectivityManager` and exposes `awaitNetwork(timeoutMs)`; `RdioClient.openSocket()` consults it and defers the WS open until the system reports an internet-capable network. `Listener.onFailure` also detects `UnknownHostException` specifically and resets `reconnectAttempts = 0` so retries stay fast even if DNS still hiccups.
- **Pin AudioService foreground while connected to keep the WS alive in the background.** Root cause for "why did the socket drop at all": MediaSessionService only foregrounds while ExoPlayer is actively playing. The silent gaps between calls let Android demote the service, after a short device-idle period Doze kicks in, defers our 30s WebSocket ping for minutes at a time, and the reverse proxy in front of the server (Cloudflare's 100s idle ceiling is the common case) closes the "idle" socket. `AudioService` now drives its foreground state off a `combine(state, isPlaying)` flow — `startForeground` with a low-priority "Listening to live feed" notification whenever the WS is connected and ExoPlayer isn't playing, hand-off to Media3's playback notification during a call, then re-assert ours when playback ends. `stopForeground(REMOVE)` only on actual disconnect or swipe-from-recents. With the service pinned foreground, Doze restrictions don't apply, the ping fires on schedule, and the WS survives long background periods.

## Version 6.10.0

Two-feature release: server-side call delay and per-talkgroup/system alert tones, wired through the admin UI, webapp playback, and Android playback. Field shapes match upstream chuot/rdio-scanner v7-wip (`Talkgroup.Alert`, `System.Alert`, `Talkgroup.Delay`, `System.Delay`) so the on-the-wire schema stays compatible with the upstream feature — except the `delay` value is **seconds** here, vs **minutes** upstream, chosen for finer control.

### Server

- **Delayer:** per-talkgroup and per-system `delay` (seconds) holds calls server-side before forwarding to listeners and downstreams. Talkgroup delay overrides system delay; either being 0 (the default) falls through to immediate emit, so existing deployments behave identically until an admin sets a value. Pending delays persist across restarts via a new `rdioScannerDelayed` table — `Delayer.Start()` on boot replays queued calls, emitting immediately for any whose timestamp has already passed and re-arming the rest. `IngestCall` routes through `Delayer.Delay(call)` instead of calling `EmitCall` directly. Schema migrations add the `delay` column to `rdioScannerTalkgroups` and `rdioScannerSystems` (default 0) on all three supported drivers and create the `rdioScannerDelayed` table.
- **Alert tones:** per-talkgroup and per-system `alert` (string) selects one of 9 built-in oscillator presets (`alert1`..`alert9`) to play as an announcement tone before each call. Talkgroup alert wins; falls back to system alert; empty on both = no tone. Server stores the preset name on both the talkgroup and system rows, exposes the full preset library (`Alerts` from `alert.go`) in the CFG payload, and surfaces both choices in the scoped systems/talkgroups maps. Two migrations add the `alert` column to `rdioScannerTalkgroups` and `rdioScannerSystems`. `oscillator.go` defines the `OscillatorData` struct shared with the webapp's existing `keypadBeeps`.
- **Admin config GET:** `GetConfig()` now emits `system.delay` and `system.alert` in each system map. Without these the admin form would post a value, the server would write it, and the next reload would zero out the form because the GET response didn't surface the field — talkgroups weren't affected because they round-trip via the `Talkgroup` struct's JSON tags.

### Webapp

- **Admin UI:** new "Delay (seconds)" input and "Alert Tone" dropdown (None / alert1..alert9) on both the talkgroup and system config forms. Captions explain the talkgroup-then-system precedence and that 0/None disables the feature.
- **Playback:** when a call arrives, the resolved alert preset's oscillator sequence is scheduled on the audio context at `currentTime` and the call audio source's `start()` is offset by the preset's duration — alert plays first, audio follows, no overlap. The CFG message handler now copies the `alerts` library off the wire payload so the playback code can look it up by name.

### Android

- New `AlertPlayer` synthesizes square / sine / triangle / sawtooth waveforms from `OscillatorBeep[]` into 16-bit mono 44.1 kHz PCM and plays via `AudioTrack`, suspending until drain.
- `CallPlayer` carries the resolved preset on each `QueuedCall`. The transition listener pauses ExoPlayer, plays the alert on `Dispatchers.IO`, then resumes the call audio — with a per-mediaId guard so seeks and pause/resume don't re-fire the tone.
- `AudioService.resolveAlertBeeps` looks up `talkgroup.alert` → `system.alert` → `config.alerts[name]` before each `enqueue`/`playNow`, matching the webapp's precedence.
- `TalkgroupDto`, `SystemDto`, `ConfigDto` carry the alert name and preset library across the wire (auto-populated by kotlinx.serialization).

## Version 6.9.2

Android-only patch release covering two background-resume bugs reported after 6.9.1 shipped. Server and webapp are unchanged but get the version bump so the whole stack stays at a single number.

### Android

- **Reconnect on resume:** users would return to the app after a long background and find themselves stuck on the Connect screen with no automatic recovery. Two real-world failure modes both ended there — Doze froze `RdioClient.scheduleReconnect`'s `delay(30s)` backoff so the retry timer never fired, and an activity destroy during a mid-reconnect cycle pinned the visible state at the last `Error`. Now `MainActivity` hooks `Lifecycle.Event.ON_RESUME` and re-fires `connectWithSavedCredentials()` when state has dropped to `Disconnected`/`Error` but a session was established earlier in this process. Cold starts (no prior session) keep landing on the profile picker — intentional UX for multi-profile setups.
- **System media notification:** lock-screen, notification-panel, Quick Settings tile, and Bluetooth-display surfaces were all blank even while audio was playing. `MediaSessionService` only calls `startForeground()` and posts its notification once a `MediaController` connects to the session; the UI was driving `CallPlayer.player` directly, so nothing ever bound and the service stayed a plain started service. `MainActivity` now builds a `MediaController` against `AudioService` in `onCreate` and releases it in `onDestroy` — UI commands keep going through `CallPlayer`, the controller exists only to wake the notification flow.
- **Audio focus:** wired `AudioAttributes(USAGE_MEDIA, CONTENT_TYPE_SPEECH, handleAudioFocus = true)` on the `ExoPlayer`. The previous setup did neither ducking for nav prompts nor pausing for phone calls, and some OEM media surfaces wouldn't recognise the player as media playback worth surfacing.
- **Diagnostic logging:** added warning-level logs at the four playback handoff points (`RdioClient.handle(Incoming.Call)` stale-generation drops and tryEmit failures, `AudioService.pipeJob` state-mismatch drops, `CallPlayer.enqueue/playNow` empty-audio drops, `Player.Listener.onPlayerError`) so future "calls aren't playing" reports can be triaged from a logcat without a code change. Drop logs at debug level for expected filter paths (hold / avoid / livefeed disabled).

## Version 6.9.1

Android transcripts integration plus a 20-item audit pass across server, webapp, and Android. Android `versionName` is now synced with the webapp/server (`6.9.1`) so the whole stack tracks a single number.

### Server

- **Crash fix:** `Clients.Map` was iterated without holding the mutex that `Add`/`Remove` took — guaranteed Go-runtime panic on concurrent map iteration vs write. Promoted to `sync.RWMutex` and added `RLock` around every iteration in `client.go` (AccessCount, Count, EmitCall, EmitConfig, EmitTranscript, EmitListenersCount).
- **Crash fix:** `db.Query()` error paths in call/log search were masked by `err != sql.ErrNoRows`, which `Query` never returns. Real errors fell through with `rows == nil` and the next `rows.Next()` segfaulted. Bail on any non-nil error; `rows.Close()` is now `defer`red right after a successful Query.
- **Data integrity:** `isDuplicateCall` formatted timestamps via `%v`, producing Go's default `2026-05-18 12:34:56 +0000 UTC` form that no DB accepts — every call was treated as non-duplicate. Now uses `db.DateTimeFormat`.
- **Data integrity:** the ingest path in `parsers.go` wrote `call.Source` as `int` while every downstream consumer type-switches on `uint`, so the source field was silently dropped from forwarded payloads. Normalised to `uint`.
- **Data integrity:** the `Sort` type switch in `call.go` had `case int:`, but `fromMap` stores Sort as `float64` (encoding/json's default for JSON numbers), so the int branch was dead and every search defaulted to ascending. Mirror of the Android `encodeDefaults` bug; switched to `case float64:`.
- **Data integrity:** LCD patch-by-talkgroup LIKE clause missed single-element JSON array literals (`[42]`), which is the most common patch shape for trunked systems. Added the `[%v]` branch.
- **Data integrity:** `log.go` date-range arithmetic used `time.Duration(v.Hour())` — treating hours as nanoseconds — so the previous-day range for descending log searches was off by up to 23 hours. Fixed to multiply by `time.Hour`.
- **Data integrity:** `log.go` DateStop query was a copy-paste of DateStart (`asc` on both); switched the second to `desc`.
- **Hardening:** RFC3339 wire format on `call.go`, `public_api.go`, and `downstream.go` now goes through `.UTC()` before `.Format` so the server's local offset can't leak when the SQL driver hands back non-UTC times.
- **Hardening:** `metaCache` had no bound and `InvalidateSearchMeta` was never called — a search hitting random `q` values grew the map without limit. Capped to 256 entries with clear-on-overflow and invalidated on `WriteCall` for both Postgres and non-Postgres branches.
- **Hardening:** Whisper transcription spawned one goroutine per call holding the full audio blob for the round-trip. Bursts could pin hundreds of audio blobs in memory. Now fronted by a buffered semaphore (cap 8).
- LCD: PATCH flag lights on every patched call, not just patched-and-avoided ones.

### Webapp

- **Stats correctness:** Calls/Hour chart was wrong on half-hour-offset timezones (IST, Newfoundland, Nepal, parts of AU). The lookup derived a UTC-hour key via `setUTCMinutes(0,0,0)`, which only zeroes minutes — for a `:30`-offset zone the result fell in the previous UTC hour and the lookup missed every server bucket. Replaced with a window-sum across the local hour's `[slot, slot+1h)` range.
- **Subscriber race:** the NO-LINK fix patched only `linked` state, but the same hazard applied to `config` / `categories` / `livefeedMap` — the early WS can fire those events before any component subscribes (`EventEmitter` has no replay). Late-mounted search/select/main panels would start with empty filter lists. Added `getConfig()` / `getCategories()` / `getLivefeedMap()` snapshot accessors; consumers seed in `ngOnInit`.
- **Resource leaks:** `main.component` and `search.component` had `ngOnDestroy` paths that only unsubscribed the event stream; their per-call `dimmerTimer`/`replayTimer` and `qDebounce`/`highlightClearTimer` `setTimeout` handles leaked across destroys. Cleared in `ngOnDestroy`.
- **Resource leaks:** when the user avoided a talkgroup whose call was being held for transcript, the per-call `setInterval` + `setTimeout` kept polling for up to 30s and would eventually push the call into a queue that no longer wanted it. `cleanQueue` now walks `pendingTranscriptCalls` and clears timers for entries whose talkgroup is no longer active; `enqueuePending` re-checks active state.

### Android

- New native client (Kotlin/Compose) ships full Whisper transcripts integration — inline on the LCD, in the history table, and in search results, with auto-fetch when a call is selected and per-row snippets under each history entry. New `TRX` WebSocket command for on-demand transcript fetches.
- 12-hour AM/PM time formatting across the LCD, call history, and search.
- RFC3339 call timestamps now parse via `java.time` (minSdk 26) so times render in the correct timezone regardless of precision or offset format.
- LCD history is now a bounded scrollable box (up to 100 rows) with a custom scrollbar overlay when content overflows, anchored to the newest call when the user is at the top.
- LCD history column widths rebalanced so the AM/PM time and long talkgroup names no longer get clipped.
- Search: results auto-refresh (debounced) as new calls land on the live feed.
- Search: the Newest/Oldest sort toggle now actually reorders results — the `sort` field was silently stripped from the WebSocket payload by `encodeDefaults = false`, so the server always returned ascending.
- Search: removed the redundant Group filter and gated the Tag filter on the server's `tagsToggle` option.
- Search: tapping play on a different row stops the current call and switches immediately instead of queueing; the active row shows Stop-icon + accent-border styling.
- **Profile switch fix:** also clears the cached `searchResults`, the held transcript map, and resets `livefeedEnabled` to true — previously a user who toggled LIVE FEED off on profile A and then switched profiles would silently drop every call on profile B until they tapped the button again.
- **Profile switch fix:** talkgroup selection defaults back to all-on for the new server (refinement of the v6.8.0 fix).
- **State race:** `CallPlayer.stopAndClear` wrote `_playing`/`_isPlaying` directly while the ExoPlayer Listener wrote the same flows asynchronously. A rapid stop-then-`playNow` could have the late listener callback flip state back to "not playing". Removed the direct writes — listener is the single writer.
- **State race:** the WebSocket message handler emitted CAL/TRX onto SharedFlows via `scope.launch`, where `scope` is the client-level scope rather than the listener's. A CAL decoded on the current listener could land in the new repo state after a profile switch, leaking a profile-A call into profile-B. The listener's generation is now re-checked inside the launched block before emitting.

## Version 6.8.1

- LCD: fixed "NO LINK" sticking after a cold reload when the websocket opened before the Angular component subscribed.
- README rewritten for the AkumasCoffin fork with setup instructions and a per-area feature overview.

## Version 6.8.0

- Stats: server now emits hourly UTC buckets and the browser bins every chart in the viewer's local IANA timezone, so Calls/Hour and Last-Hour Activity stop drifting between client and server.
- Stats: `LastCall` emitted as RFC3339 so the browser parses it as UTC.
- Android (`android-v1.0.2`): fixed profile switching kicking the app to the home screen and carrying stale system/talkgroup state across servers.

## Version 6.7.2

- Stats: aggregate time buckets in Go rather than via per-DB-vendor SQL date functions, so MySQL/SQLite/Postgres behave identically.

## Version 6.7.1

- Whisper-based call transcription with per-system enable; transcripts are cached server-side and exposed on every CAL frame.
- Postgres `pg_trgm` and BRIN indexes on the calls table for fast transcript keyword search.
- New public REST API for read-only call queries (system/talkgroup/date filters, pagination).
- Stats: per-talkgroup and per-unit leaderboards now count units pulled from per-call `sources` JSON, picking up entries that never appear as the call's primary `source`.
- New native Android client (Kotlin/Compose) with livefeed playback, talkgroup selector, presets, multi-profile connection management, deeplink-shareable call URLs, and Media3-backed background audio (`android-v1.0.0`).
- Android: APK outputs named `rdio-<version>[-<type>].apk`; release builds ship hardened R8 rules so CAL frames decode after minification.
- Android: edge-to-edge layout respects the system bars (`android-v1.0.1`).

## Version 6.6.6

- Fixed admin config save race condition that could freeze the webapp and prevent settings from displaying.
- Fixed server log showing system hostname instead of actual listen address.
- Fixed handling of empty/null Umami analytics fields when saving from admin panel.
- Binaries now include the fully built Angular webapp.

## Version 6.6.5

- New Umami analytics integration, configurable from the admin options page.
- Dynamic script injection for Umami tracking, loaded/removed when settings change.
- Event tracking for livefeed start/stop, call playback, call search, and call download.

## Version 6.6.4

- API call upload log messages now display the API key's ident name for easier source identification.
- Added PostgreSQL database support.
