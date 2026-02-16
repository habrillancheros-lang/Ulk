use anyhow::Result;
use serde::{Deserialize, Serialize};
use std::process::Command;

#[derive(Debug, Serialize, Deserialize)]
pub struct DiagnosticResult {
    pub overall_status: Status,
    pub skills_detected: usize,
    pub categories: Vec<Category>,
    pub recent_activity: Vec<Activity>,
}

#[derive(Debug, Serialize, Deserialize)]
pub enum Status {
    Healthy,
    Warning,
    Error,
}

#[derive(Debug, Serialize, Deserialize)]
pub struct Category {
    pub name: String,
    pub count: usize,
    pub max: usize,
    pub status: Status,
}

#[derive(Debug, Serialize, Deserialize)]
pub struct Activity {
    pub timestamp: String,
    pub status: Status,
    pub message: String,
}

pub fn run_diagnostic() -> Result<DiagnosticResult> {
    // Run the actual diagnostic script
    let output = Command::new("bash")
        .arg("-c")
        .arg("find -L ~/.claude/commands/ulk/agents -name '*.md' 2>/dev/null | wc -l")
        .output()?;

    let skills_count = String::from_utf8_lossy(&output.stdout)
        .trim()
        .parse::<usize>()
        .unwrap_or(0);

    // Check if installation is healthy
    let overall_status = if skills_count > 50 {
        Status::Healthy
    } else if skills_count > 20 {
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
        get_category_count("frontend", 10),
        get_category_count("analyze", 10),
        get_category_count("deploy", 10),
        get_category_count("test", 10),
    ];

    // Mock recent activity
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

fn get_category_count(category: &str, max: usize) -> Category {
    let output = Command::new("bash")
        .arg("-c")
        .arg(format!(
            "find -L ~/.claude/commands/ulk/{} -name '*.md' 2>/dev/null | wc -l",
            category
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

    let status = if count >= max * 7 / 10 {
        Status::Healthy
    } else if count >= max * 3 / 10 {
        Status::Warning
    } else {
        Status::Error
    };

    Category {
        name: category.to_string(),
        count,
        max,
        status,
    }
}
