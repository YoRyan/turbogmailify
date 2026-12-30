# Turbogmailify

Turbogmailify is a self-hosted replacement for Gmail's built-in POP3 importer, which was sunset in January 2026. It collects emails from IMAP servers and imports them using Google's official [Gmail API](https://developers.google.com/workspace/gmail/api/guides). In addition to still being available, Turbogmailify is also much faster and more flexible compared to Google's former POP importer.

### Features and Limitations

✅ Speed: Turbogmailify polls your IMAP inbox every few minutes, as opposed to Google's POP importer, which was notorious for taking up to an hour between refreshes. On many IMAP servers, Turbogmailify can take advantage of the IDLE command to achieve instantaneous detection of new emails.

✅ Flexibility: You can configure Turbogmailify to check multiple IMAP accounts and apply custom labels to the emails it imports.

✅ Reliability: The final import step, expunging the original message from the IMAP inbox, is executed by Turbogmailify if and only if the message has been successfully imported into Gmail. Turbogmailify checks the Junk folder, too, so you won't lose any important messages that have been marked false positives.

⚒️ Classification: Gmail's label classification and custom filter features seem to work only sporadically on imported emails.\* Consider using your IMAP inbox's filters, if available, as a reliable alternative.

⚒️ Spam Filtering: Gmail's spam classifier seems to treat imported messages as a separate case and may require considerable re-training to classify spam effectively. By default, Turbogmailify applies the Spam label to emails imported from your IMAP Junk folder, so it can piggyback on the spam filter equipped by your IMAP inbox.

*\* According to [one](https://github.com/YoRyan/turbogmailify/pull/47) report, "Has the words" and "To" filters work, but not filters on "From."*

### FAQ

#### Why not just forward email to my Gmail inbox?

If you just forward your emails over the email network, Google has a nasty habit of silently dropping messages that look like spam, including false positives. Such "spam" will also count against your domain's trustworthiness score, making it all the more difficult for subsequent messages to get through. The end result is a spiral of unreliable delivery that your important messages will never be able to escape from.

#### What about paid services? [Gomailify](https://www.gomailify.com/)? [Postdirect](https://postdirect.net/mailbox)?

Paying somebody to provide this service for you is certainly easier than deploying a solution like Turbogmailify. But if you have the skills to run self-hosted software, why not cut out the middleman? This is your private email we're talking about, after all—some of your most sensitive personal communications.

If running cost is a concern, you needn't necessarily pay for a VPS just to run Turbogmailify. Your IMAP inbox is already doing the heavy lifting of maintaining multiple 9's of availability to receive email, so a forwarder like Turbogmailify just needs be available *most* of the time. A home server with a residential Internet connection will do just fine.

#### What about other self-hosted solutions? [Fetch2Gmail](https://github.com/threehappypenguins/fetch2gmail)? [InboxBridge](https://github.com/tdferreira/inboxbridge)?

Brevity is the soul of wit: Turbogmailify accomplishes everything it needs to do in less than 1000 lines of easily auditable Go [code](main.go) (reputable imports excepted). The forwarding algorithm is entirely stateless, and there are no web UI's, SQL databases, or giant LLM-written commits here. Turbogmailify's development history dates back to [2024](https://youngryan.com/2024/check-emails-from-gmail-briskly-go-getmail/) and has served as the author's principal way to import email since then. Knock on wood, it has yet to lose a single message.

#### What about IMAP to IMAP syncing? [imapsync](https://imapsync.lamiral.info/)? [Magpie](https://github.com/FynleyMsg/Magpie)?

Turbogmailify is engineered specifically for Gmail and supports Gmail's OAuth flow and labels system. Interacting with a Gmail inbox as if it were just an ordinary IMAP server will always result in some level of friction.

## Usage

### How to Obtain

Official container images are available from Docker Hub (`docker.io/YoRyan/turbogmailify`) and GitHub (`ghcr.io/YoRyan/turbogmailify`). Breaking changes will always result in a major version bump and a new Git branch and registry tag to track updates for that version. The `latest` tag always points to the newest code and makes no guarantees about backwards compatibility. As there is currently only one major version, there is only one other tag: `1`, which contains the exact same code as `latest`.

To build the program yourself, install Go, and then run `go build` in the source repository.

### Google Cloud Setup

The setup process is very similar to that of [gog](https://gogcli.sh/quickstart.html#2-get-an-oauth-client), the Google CLI that has become so fashionable among OpenClaw users.

1. [Create](https://console.cloud.google.com/projectcreate) a project for your Turbogmailify instance in Google Cloud Console.
2. [Enable](https://console.cloud.google.com/apis/api/gmail.googleapis.com) the Gmail API for this project.
3. [Configure](https://console.cloud.google.com/auth/branding) your project's OAuth branding. Personal Google accounts can only create "External" projects, but this is okay.
4. Your project will be initialized in the "Testing" state. You'll have to [add](https://console.cloud.google.com/auth/audience) yourself (or whichever Google account you want to forward mail to) as a test user.
5. [Publish](https://console.cloud.google.com/auth/audience) your project to change its status to "In Production." This allows your credentials to live longer than 1 week. You do not need to complete the verification process.
6. [Create](https://console.cloud.google.com/auth/clients) a new client for your project. Choose the "Desktop" type.
7. Download the JSON secrets file that Google provides for your client.

### Write the Configuration File

Turbogmailify accepts a single configuration file in TOML or JSON format. TOML is recommended for new users, but to preserve backwards compatibility with the first versions of the program, JSON remains the default format. You can opt into the TOML format by passing the `-toml` argument.

It's handy to keep a TOML-to-JSON [converter](https://transform.tools/toml-to-json) or JSON [validator](https://jsonlint.com/) nearby when authoring your configuration file.

#### Imap Section

The `Imap` key specifies a TOML or JSON array of IMAP accounts to connect to and retrieve messages from.

##### Imap.Address

The address of the IMAP server, in `address:port` format. The endpoint used must support implicit TLS. (Most modern IMAP servers have support for this.)

```toml
[[Imap]] # double brackets for an array of tables
Address = "imap.purelymail.com:993"
```

```json
{
  "Imap": [
    {
      "Address": "imap.purelymail.com:993"
    }
  ]
}
```

##### Imap.Username

##### Imap.Password

The credentials used to authenticate with the IMAP server.

```toml
[[Imap]]
Username = "AzureDiamond@example.com"
Password = "hunter2"
```

```json
{
  "Imap": [
    {
      "Username": "AzureDiamond@example.com",
      "Password": "hunter2"
    }
  ]
}
```

##### Imap.Folders

A collection of key-value pairs that maps IMAP folder names to *arrays* of Gmail labels. Specifying a mapping is optional; if this option is not supplied, Turbogmailify uses the INBOX and Junk mapping depicted in this sample.

Please note that Gmail labels must be specified using their unique identifiers, not their human-readable names. For built-in "system" labels, these values are identical, but "user" labels have randomly generated identifiers. You can obtain these identifiers by running the Google App Script [included](/List%20Gmail%20Labels.js) in this repository against [your account](https://script.google.com/home). 

```toml
[[Imap]]
# Insert other Imap values here.

# The order of these headings is significant. We are using an inline table.
[Imap.Folders]
INBOX = ["INBOX"] # arrays of strings!
Junk = ["SPAM"]
```

```json
{
  "Imap": [
    {
      "Folders": {
        "INBOX": [
          "INBOX"
        ],
        "Junk": [
          "SPAM"
        ]
      }
    }
  ]
}
```

##### Imap.FailedFolders

A collection of key-value pairs that maps IMAP folder names to other IMAP folders. Specifying this mapping is optional—but recommended. It instructs Turbogmailify what to do with emails that cannot be successfully uploaded to Gmail.

The Gmail API does not allow every valid email message to be uploaded; it prohibits a few corner cases, such as messages [containing](https://support.google.com/mail/answer/6590) .exe attachments. When the `FailedFolders` mapping is configured and Turbogmailify encounters a prohibited message, the program removes the message from the source folder and moves it into the corresponding "failed" folder. This way, it will not attempt to upload the same message again, and the message will also be available for easy inspection.

The wildcard key `*` specifies a failed folder for any source folders that do not already have explicit mappings.

If `FailedFolders` is not configured, Turbogmailify will use an in-memory store to remember which messages shouldn't be retried. However, in the event of a program restart it will have lost this information and will attempt to upload the messages again, wasting bandwidth and API calls.

```toml
[[Imap]]
# Insert other Imap values here.

# The order of these headings is significant. We are using an inline table.
[Imap.FailedFolders]
"*" = "Failed" # just a string
```

```json
{
  "Imap": [
    {
      "FailedFolders": {
        "*": "Failed"
      }
    }
  ]
}
```

##### Imap.ArchiveFolders

A collection of key-value pairs that maps IMAP folder names to other IMAP folders. Specifying this mapping is optional. It instructs Turbogmailify to move emails into a designated "archive" IMAP folder rather than expunge them from the IMAP server.

The wildcard key `*` specifies an archive folder for any source folders that do not already have explicit mappings.

```toml
[[Imap]]
# Insert other Imap values here.

# The order of these headings is significant. We are using an inline table.
[Imap.ArchiveFolders]
Junk = "JunkArchive" # just a string
"*" = "Archive"
```

```json
{
  "Imap": [
    {
      "ArchiveFolders": {
        "Junk": "JunkArchive",
        "*": "Archive"
      }
    }
  ]
}
```

##### Imap.IdleFolder

The IMAP protocol allows a client to use the IDLE command, if it is available, to receive instantaneous notifications of incoming mail for a single folder. The `IdleFolder` option specifies which folder Turbogmailify will watch. This is optional; if omitted, Turbogmailify idles on the INBOX folder by default.

Regardless of these IDLE notifications, Turbogmailify checks all configured folders at least as often as every 5 minutes.

```toml
[[Imap]]
IdleFolder = "INBOX"
```

```json
{
  "Imap": [
    {
      "IdleFolder": "INBOX"
    }
  ]
}
```

##### Imap.TlsCompat

Some IMAP servers reject Turbogmailify's logins with "authentication failed" even though the credentials are correct and work in other email programs. This is known to happen with web.de. If you are affected, set this option to connect with TLS 1.2 and a fixed list of cipher suites, which these servers accept. This is optional; if omitted, Turbogmailify uses Go's default TLS settings.

```toml
[[Imap]]
Address = "imap.web.de:993"
TlsCompat = true
```

```json
{
  "Imap": [
    {
      "Address": "imap.web.de:993",
      "TlsCompat": true
    }
  ]
}
```

##### Imap.NeverMarkSpam

A collection of key-value pairs that maps IMAP folder names to booleans. Specifying this mapping is optional. It sets the Gmail "Never Mark Spam" flag for uploaded emails on a per-folder basis.

The wildcard key `*` specifies a boolean value for any source folders that do not already have explicit mappings.

If no mapping is configured, the default mapping is the one depicted in this sample:

```toml
[[Imap]]
# Insert other Imap values here.

# The order of these headings is significant. We are using an inline table.
[Imap.NeverMarkSpam]
Junk = true # because we expect to add the spam label anyway
"*" = false # a boolean; no quotes
```

```json
{
  "Imap": [
    {
      "NeverMarkSpam": {
        "Junk": true,
        "*": false
      }
    }
  ]
}
```

##### Imap.ProcessForCalendar

A collection of key-value pairs that maps IMAP folder names to booleans. Specifying this mapping is optional. It sets the Gmail "Process For Calendar" flag for uploaded emails on a per-folder basis.

The wildcard key `*` specifies a boolean value for any source folders that do not already have explicit mappings.

If no mapping is configured, the default mapping is the one depicted in this sample:

```toml
[[Imap]]
# Insert other Imap values here.

# The order of these headings is significant. We are using an inline table.
[Imap.ProcessForCalendar]
Junk = false # a boolean; no quotes
"*" = true
```

```json
{
  "Imap": [
    {
      "ProcessForCalendar": {
        "Junk": false,
        "*": true
      }
    }
  ]
}
```

#### Secrets Section

The Secrets key must contain all the JSON data from the `credentials.json` file that Google provides you in step #5 of [#Google Cloud Setup](#google-cloud-setup).

For a TOML configuration file, paste the entire contents of the credentials file as a string:

```toml
Secrets = '''
{"installed":{"auth_provider_x509_cert_url":"https://www.googleapis.com/oauth2/v1/certs","auth_uri":"https://accounts.google.com/o/oauth2/auth","client_id":"xxx.apps.googleusercontent.com","client_secret":"GOCSPX-xxx","project_id":"turbogmailify","redirect_uris":["http://localhost"],"token_uri":"https://oauth2.googleapis.com/token"}}
'''
```

For a JSON configuration file, incorporate the JSON contents of the credentials file as data within the Secrets key:

```json
{
  "Secrets": {
    "installed": {
      "auth_provider_x509_cert_url": "https://www.googleapis.com/oauth2/v1/certs",
      "auth_uri": "https://accounts.google.com/o/oauth2/auth",
      "client_id": "xxx.apps.googleusercontent.com",
      "client_secret": "GOCSPX-xxx",
      "project_id": "turbogmailify",
      "redirect_uris": [
        "http://localhost"
      ],
      "token_uri": "https://oauth2.googleapis.com/token"
    }
  }
}
```

#### Tokens Section

The Tokens key must contain the access and refresh tokens used to authenticate with Google. You obtain these tokens by running Turbogmailify with the `-auth` flag.

Assuming a TOML configuration file (omit `-toml` for a JSON configuration file), in a terminal, run:

```
$ go build
# Order is significant; flags must come before the config file path.
$ ./turbogmailify -auth -toml myconfig.file
```

(or)

```
$ docker run -it --rm -v ./myconfig.file:/turbogmailify.conf ghcr.io/yoryan/turbogmailify:1 -auth -toml /turbogmailify.conf
```

After completing this flow, you'll receive the tokens in the form of JSON data.

For a TOML configuration file, paste the entire JSON contents as a string:

```toml
Tokens = '''
{"access_token":"xxx","token_type":"Bearer","refresh_token":"xxx","expiry":"2026-04-04T09:02:00.907727817Z"}
'''
```

For a JSON configuration file, incorporate the JSON contents as data within the Tokens key:

```json
{
  "Tokens": {
    "access_token": "xxx",
    "token_type": "Bearer",
    "refresh_token": "xxx",
    "expiry": "2026-04-04T09:02:00.907727817Z"
  } 
}
```

### Regular Operations

With your configuration file fully populated, you can run Turbogmailify without the `-auth` flag, and the program will run indefinitely and start forwarding mail. (If using a TOML configuration file, you must still pass the `-toml` flag.)

A suggested systemd service is as follows:

```
[Unit]
Description=Turbogmailify IMAP to Gmail

[Service]
Type=exec
ExecStart=/usr/local/bin/turbogmailify -toml /etc/turbogmailify.conf
Restart=always
RestartSec=10s

[Install]
WantedBy=multi-user.target
```

A suggested Docker Compose service is as follows:

```yaml
services:
  turbogmailify:
    image: ghcr.io/yoryan/turbogmailify:1
    container_name: turbogmailify
    restart: unless-stopped
    configs:
      - source: turbogmailify
        target: /turbogmailify.conf
    # Not necessary if using a JSON configuration file.
    command: -toml /turbogmailify.conf
configs:
  turbogmailify:
    content: |
      Secrets = '''
      {"installed":{"auth_provider_x509_cert_url":"https://www.googleapis.com/oauth2/v1/certs","auth_uri":"https://accounts.google.com/o/oauth2/auth","client_id":"xxx.apps.googleusercontent.com","client_secret":"GOCSPX-xxx","project_id":"turbogmailify","redirect_uris":["http://localhost"],"token_uri":"https://oauth2.googleapis.com/token"}}
      '''
      Tokens = '''
      {"access_token":"xxx","token_type":"Bearer","refresh_token":"xxx","expiry":"2026-04-04T09:02:00.907727817Z"}
      '''

      [[Imap]]
      Address = "imap.purelymail.com:993"
      Username = "AzureDiamond@example.com"
      Password = "hunter2"
```
