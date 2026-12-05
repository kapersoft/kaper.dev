use serde::Serialize;

#[derive(Debug, Clone, Copy, Serialize)]
pub struct Role {
    pub title: &'static str,
    pub company: &'static str,
}

#[derive(Debug, Clone, Copy, Serialize)]
pub struct Link {
    pub label: &'static str,
    pub url: &'static str,
    pub description: Option<&'static str>,
    pub icon: &'static str,
}

#[derive(Debug, Clone, Copy, Serialize)]
pub struct LinkGroup {
    pub heading: &'static str,
    pub links: &'static [Link],
}

#[derive(Debug, Clone, Copy, Serialize)]
pub struct Profile {
    pub name: &'static str,
    pub roles: &'static [Role],
    pub location: &'static str,
    pub location_url: &'static str,
    pub bio: &'static str,
    pub headshot: &'static str,
    pub link_groups: &'static [LinkGroup],
}

pub const PROFILE: Profile = Profile {
    name: "Jan Willem Kaper",
    roles: &[
        Role {
            title: "Engineering Manager",
            company: "Paragin Group",
        },
        Role {
            title: "All-round software developer",
            company: "Kapersoft",
        },
    ],
    location: "Amersfoort, The Netherlands",
    location_url: "https://maps.apple/p/qheCmp7aQBTfde",
    bio: "Building teams and thoughtful software with PHP, Laravel, JavaScript and Vue.js. Based in the Netherlands, working across the full stack.",
    headshot: "/images/headshot.jpg",
    link_groups: &[
        LinkGroup {
            heading: "Work",
            links: &[
                Link {
                    label: "Paragin Group",
                    url: "https://paragin.com",
                    description: Some("Helping everyone reach their potential in education, career and life"),
                    icon: "building",
                },
                Link {
                    label: "Remindo",
                    url: "https://remindo.com",
                    description: Some("The complete assessment and exam platform"),
                    icon: "graduation-cap",
                },
            ],
        },
        LinkGroup {
            heading: "Contact",
            links: &[
                Link {
                    label: "Github",
                    url: "https://github.com/kapersoft",
                    description: Some("Open source & side projects"),
                    icon: "github",
                },
                Link {
                    label: "LinkedIn",
                    url: "https://www.linkedin.com/in/jwkaper/",
                    description: Some("Connect with me on LinkedIn"),
                    icon: "linkedin",
                },
                Link {
                    label: "Email",
                    url: "mailto:kapersoft@gmail.com",
                    description: Some("kapersoft@gmail.com"),
                    icon: "mail",
                },
            ],
        },
    ],
};
