use anyhow::Result;
use std::time::SystemTime;

use crate::diagnostic::{DiagnosticResult, run_diagnostic};

#[derive(Debug)]
pub struct App {
    pub status: DiagnosticResult,
    pub selected_index: usize,
    pub show_details: bool,
    pub last_check: SystemTime,
}

impl App {
    pub fn new() -> Result<Self> {
        let status = run_diagnostic()?;
        Ok(Self {
            status,
            selected_index: 0,
            show_details: false,
            last_check: SystemTime::now(),
        })
    }

    pub fn refresh(&mut self) -> Result<()> {
        self.status = run_diagnostic()?;
        self.last_check = SystemTime::now();
        Ok(())
    }

    pub fn toggle_details(&mut self) {
        self.show_details = !self.show_details;
    }

    pub fn next(&mut self) {
        let items_count = self.status.categories.len();
        if items_count > 0 {
            self.selected_index = (self.selected_index + 1) % items_count;
        }
    }

    pub fn previous(&mut self) {
        let items_count = self.status.categories.len();
        if items_count > 0 {
            if self.selected_index == 0 {
                self.selected_index = items_count - 1;
            } else {
                self.selected_index -= 1;
            }
        }
    }

    pub fn select(&mut self) {
        // Handle selection action
        self.show_details = true;
    }
}
