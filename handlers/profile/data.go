package profile

import "strings"

type Profile struct {
	Name        string
	Roles       []Role
	Location    string
	LocationURL string
	Bio         string
	Headshot    string
	LinkGroups  []LinkGroup
}

type Role struct {
	Title   string
	Company string
}

type LinkGroup struct {
	Heading string
	Links   []Link
}

type Link struct {
	Label       string
	URL         string
	Description string
	Icon        string
}

func (l Link) IsExternal() bool {
	return !strings.HasPrefix(l.URL, "mailto:")
}

func Default() Profile {
	return Profile{
		Name: "Jan Willem Kaper",
		Roles: []Role{
			{
				Title:   "Engineering Manager",
				Company: "Paragin Group",
			},
			{
				Title:   "All-round software developer",
				Company: "Kapersoft",
			},
		},
		Location:    "Amersfoort, The Netherlands",
		LocationURL: "https://maps.apple/p/qheCmp7aQBTfde",
		Bio:         "Building teams and thoughtful software with PHP, Laravel, JavaScript and Vue.js. Based in the Netherlands, working across the full stack.",
		Headshot:    "/images/headshot.jpg",
		LinkGroups: []LinkGroup{
			{
				Heading: "Work",
				Links: []Link{
					{
						Label:       "Paragin Group",
						URL:         "https://paragin.com",
						Description: "Helping everyone reach their potential in education, career and life",
						Icon:        "building",
					},
					{
						Label:       "Remindo",
						URL:         "https://remindo.com",
						Description: "The complete assessment and exam platform",
						Icon:        "graduation-cap",
					},
				},
			},
			{
				Heading: "Contact",
				Links: []Link{
					{
						Label:       "Github",
						URL:         "https://github.com/kapersoft",
						Description: "Open source & side projects",
						Icon:        "github",
					},
					{
						Label:       "LinkedIn",
						URL:         "https://www.linkedin.com/in/jwkaper/",
						Description: "Connect with me on LinkedIn",
						Icon:        "linkedin",
					},
					{
						Label:       "Email",
						URL:         "mailto:kapersoft@gmail.com",
						Description: "kapersoft@gmail.com",
						Icon:        "mail",
					},
				},
			},
		},
	}
}
