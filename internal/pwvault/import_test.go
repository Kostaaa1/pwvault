package pwvault

import (
	"strings"
	"testing"

	"github.com/Kostaaa1/pass/internal/fs"
	"github.com/stretchr/testify/require"
)

func TestImportCSV(t *testing.T) {
	testCases := map[string]struct {
		csv string
		// expected []int
	}{
		"Google Password Manager": {
			csv: `name,url,username,password,note
Google,https://accounts.google.com,user@gmail.com,SuperSecret123!,My Google account
Facebook,https://www.facebook.com,john.doe,MyFBPass456,Social media login
GitHub,https://github.com,johndoe,GH!Secure789,Development account`,
		},
		"Apple Passwords": {
			csv: `Title,URL,Username,Password,Notes,OTPAuth
Apple ID,https://appleid.apple.com,user@icloud.com,Apple@Pass123,Main Apple account,
Twitter,https://twitter.com,myhandle,Tw1tt3r!Pass,Personal Twitter,
Amazon,https://www.amazon.com,shopper@email.com,Amaz0n#Secure,Shopping account,otpauth://totp/Amazon`,
		},
		"1Password": {
			csv: `title,website,username,password,notes,otp
Dropbox,https://www.dropbox.com,user@example.com,Dr0pb0x!Pass,Cloud storage,
LinkedIn,https://www.linkedin.com,professional@email.com,L!nkedIn456,Professional network,
Spotify,https://www.spotify.com,music@lover.com,Sp0t!fy789,Music streaming,otpauth://totp/Spotify`,
		},
		"Bitwarden": {
			csv: `folder,favorite,type,name,notes,fields,reprompt,login_uri,login_username,login_password,login_totp
Personal,1,login,Netflix,Streaming service,,,https://www.netflix.com,viewer@email.com,N3tfl!xPass,
Work,0,login,Slack,Team communication,,,https://slack.com,worker@company.com,Sl@ck#2024,
Banking,1,login,Bank of America,Main bank account,,,https://www.bankofamerica.com,account123,B@nk!Secure99,otpauth://totp/BofA`,
		},
		"LastPass": {
			csv: `url,username,password,extra,name,grouping,fav
https://www.reddit.com,redditor123,R3dd!t@Pass,Social news,Reddit,Social,1
https://www.paypal.com,buyer@email.com,P@yP@l!Secure,Payment service,PayPal,Finance,1
https://www.steam.com,gamer2024,St3@m#Gaming,Gaming platform,Steam,Gaming,0`,
		},
		"KeePass": {
			csv: `Group,Title,UserName,Password,URL,Notes
,Gmail,myemail@gmail.com,Gm@!l2024Pass,https://mail.google.com,Primary email account
Development,GitLab,devuser,G!tL@b!456Secure,https://gitlab.com,Work repositories
Shopping,eBay,ebay_shopper,3B@y#Shopping99,https://www.ebay.com,Online auction account`,
		},
	}

	root, _ := fs.RootPath()

	for tn, tc := range testCases {
		tn, tc := tn, tc

		reader := strings.NewReader(tc.csv)

		t.Run(tn, func(t *testing.T) {
			err := importFromCSV(reader, root, ".gpg", func(entryPath, data string) {
				t.Log(entryPath)
				t.Log(data)
			})
			require.NoError(t, err)
		})

	}
}
