use anyhow::Result;
use serde::{Deserialize, Serialize};
use std::process::Command;

// Thresholds for overall health status
const HEALTHY_THRESHOLD: usize = 50;
const WARNING_THRESHOLD: usize = 20;

// Category health thresholds (as percentages)
const CATEGORY_HEALTHY_PERCENT: usize = 70;
const CATEGORY_WARNING_PERCENT: usize = 30;

/// Result of a diagnostic scan of the ulk installation
#[derive(Debug, Serialize, Deserialize)]
pub struct DiagnosticResult {
    pub overall_status: Status,
    pub skills_detected: usize,
    pub categories: Vec<Category>,
    pub recent_activity: Vec<Activity>,
}

/// Health status indicator
#[derive(Debug, Serialize, Deserialize)]
pub enum Status {
    Healthy,
    Warning,
    Error,
}

/// Represents a category of skills (agents, frontend, etc.)
#[derive(Debug, Serialize, Deserialize)]
pub struct Category {
    pub name: String,
    pub count: usize,
    pub max: usize,
    pub status: Status,
}

/// Represents a recent activity event
#[derive(Debug, Serialize, Deserialize)]
pub struct Activity {
    pub timestamp: String,
    pub status: Status,
    pub message: String,
}

/// Runs a diagnostic scan of the ulk installation
///
/// Counts skills in ~/.claude/commands/ulk/* and determines health status
pub fn run_diagnostic() -> Result<DiagnosticResult> {
    // Count agents in the main directory
    let output = Command::new("bash")
        .arg("-c")
        .arg("find -L ~/.claude/commands/ulk/agents -name '*.md' 2>/dev/null | wc -l")
        .output()?;

    let skills_count = String::from_utf8_lossy(&output.stdout)
        .trim()
        .parse::<usize>()
        .unwrap_or(0);

    // Determine overall health status based on skill count
    let overall_status = if skills_count > HEALTHY_THRESHOLD {
        Status::Healthy
    } else if skills_count > WARNING_THRESHOLD {
        Status::Warning
    } else {
        Status::Error
    };

    // Get category counts
    let categories = vec![
        Category {
            name: "Agents".to_string(),
            count: skills_count,
            max: 59,
            status: if skills_count >= 50 { Status::Healthy } else { Status::Warning },
        },
        get_category_count("Frontend", "frontend", 10),
        get_category_count("Analyze", "analyze", 10),
        get_category_count("Deploy", "deploy", 10),
        get_category_count("Test", "test", 10),
    ];

    // TODO: Replace with real activity data from ulk logs
    // Mock recent activity (temporary)
    let recent_activity = vec![
        Activity {
            timestamp: "10:42".to_string(),
            status: Status::Healthy,
            message: "bruce invoked successfully".to_string(),
        },
        Activity {
            timestamp: "10:38".to_string(),
            status: Status::Healthy,
            message: "spec-writer completed (2.3s)".to_string(),
        },
        Activity {
            timestamp: "10:35".to_string(),
            status: Status::Warning,
            message: "robocop: python3 not found".to_string(),
        },
        Activity {
            timestamp: "10:30".to_string(),
            status: Status::Healthy,
            message: "Installation verified".to_string(),
        },
    ];

    Ok(DiagnosticResult {
        overall_status,
        skills_detected: skills_count,
        categories,
        recent_activity,
    })
}

/// Counts skills in a specific category directory and determines its health
fn get_category_count(display_name: &str, dir_name: &str, max: usize) -> Category {
    let output = Command::new("bash")
        .arg("-c")
        .arg(format!(
            "find -L ~/.claude/commands/ulk/{} -name '*.md' 2>/dev/null | wc -l",
            dir_name
        ))
        .output();

    let count = if let Ok(output) = output {
        String::from_utf8_lossy(&output.stdout)
            .trim()
            .parse::<usize>()
            .unwrap_or(0)
    } else {
        0
    };

    let status = if count >= max * CATEGORY_HEALTHY_PERCENT / 100 {
        Status::Healthy
    } else if count >= max * CATEGORY_WARNING_PERCENT / 100 {
        Status::Warning
    } else {
        Status::Error
    };

    Category {
        name: display_name.to_string(),
        count,
        max,
        status,
    }
}
