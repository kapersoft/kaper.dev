use std::fs;
use std::path::Path;

#[laravel::test]
fn dependabot_version_updates_run_daily() {
    let manifest_dir = Path::new(env!("CARGO_MANIFEST_DIR"));
    let content = fs::read_to_string(manifest_dir.join(".github/dependabot.yml"))
        .expect(".github/dependabot.yml should be readable");

    let mut version: Option<u8> = None;
    let mut ecosystems = Vec::new();
    let mut intervals = Vec::new();

    for line in content.lines() {
        let trimmed = line.trim();
        if trimmed.is_empty() || trimmed.starts_with('#') {
            continue;
        }

        if let Some(value) = trimmed.strip_prefix("version:") {
            version = value.trim().parse().ok();
        } else if let Some(value) = trimmed.strip_prefix("- package-ecosystem:") {
            ecosystems.push(value.trim().trim_matches('"').to_owned());
        } else if let Some(value) = trimmed.strip_prefix("interval:") {
            intervals.push(value.trim().trim_matches('"').to_owned());
        } else {
            assert!(
                !trimmed.starts_with("day:"),
                "daily Dependabot schedules must not specify a day"
            );
        }
    }

    assert_eq!(version, Some(2));
    assert!(!ecosystems.is_empty());
    assert_eq!(intervals.len(), ecosystems.len());
    assert!(intervals.iter().all(|interval| interval == "daily"));

    ecosystems.sort();
    assert_eq!(ecosystems, vec!["cargo", "github-actions"]);
}

#[laravel::test]
fn weekly_deployment_workflow_is_not_present() {
    let manifest_dir = Path::new(env!("CARGO_MANIFEST_DIR"));

    assert!(!manifest_dir.join(".github/workflows/weekly-deployment.yml").exists());
}
