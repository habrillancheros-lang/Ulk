# Exemple de Code : ulk-tui avec Ratatui

**Démonstration** : Diagnostic Dashboard simple

---

## Structure du Projet

```
ulk-tui/
├── Cargo.toml
└── src/
    ├── main.rs           # Entry point
    ├── app.rs            # App state
    ├── ui.rs             # UI rendering
    └── diagnostic.rs     # Diagnostic logic
```

---

## Cargo.toml

```toml
[package]
name = "ulk-tui"
version = "0.1.0"
edition = "2021"

[dependencies]
ratatui = "0.28"
crossterm = "0.28"
clap = { version = "4", features = ["derive"] }
serde = { version = "1", features = ["derive"] }
anyhow = "1"

[[bin]]
name = "ulk-tui"
path = "src/main.rs"
```

---

## src/main.rs

```rust
use anyhow::Result;
use crossterm::{
    event::{self, DisableMouseCapture, EnableMouseCapture, Event, KeyCode},
    execute,
    terminal::{disable_raw_mode, enable_raw_mode, EnterAlternateScreen, LeaveAlternateScreen},
};
use ratatui::{
    backend::CrosstermBackend,
    Terminal,
};
use std::io;

mod app;
mod ui;
mod diagnostic;

use app::App;
use ui::ui;

fn main() -> Result<()> {
    // Setup terminal
    enable_raw_mode()?;
    let mut stdout = io::stdout();
    execute!(stdout, EnterAlternateScreen, EnableMouseCapture)?;
    let backend = CrosstermBackend::new(stdout);
    let mut terminal = Terminal::new(backend)?;

    // Create app state
    let app = App::new()?;
    let res = run_app(&mut terminal, app);

    // Restore terminal
    disable_raw_mode()?;
    execute!(
        terminal.backend_mut(),
        LeaveAlternateScreen,
        DisableMouseCapture
    )?;
    terminal.show_cursor()?;

    if let Err(err) = res {
        println!("Error: {:?}", err);
    }

    Ok(())
}

fn run_app<B: ratatui::backend::Backend>(
    terminal: &mut Terminal<B>,
    mut app: App,
) -> Result<()> {
    loop {
        terminal.draw(|f| ui(f, &mut app))?;

        if let Event::Key(key) = event::read()? {
            match key.code {
                KeyCode::Char('q') => return Ok(()),
                KeyCode::Char('r') => app.refresh()?,
                KeyCode::Char('d') => app.toggle_details(),
                KeyCode::Up => app.previous(),
                KeyCode::Down => app.next(),
                KeyCode::Enter => app.select(),
                _ => {}
            }
        }
    }
}
```

---

## src/app.rs

```rust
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
```

---

## src/diagnostic.rs

```rust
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
            status: Status::Healthy,
        },
        Category {
            name: "Frontend".to_string(),
            count: 7,
            max: 10,
            status: Status::Healthy,
        },
        Category {
            name: "Analyze".to_string(),
            count: 5,
            max: 10,
            status: Status::Healthy,
        },
        Category {
            name: "Deploy".to_string(),
            count: 5,
            max: 10,
            status: Status::Healthy,
        },
        Category {
            name: "Test".to_string(),
            count: 2,
            max: 10,
            status: Status::Warning,
        },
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
```

---

## src/ui.rs

```rust
use ratatui::{
    layout::{Alignment, Constraint, Direction, Layout, Rect},
    style::{Color, Modifier, Style},
    text::{Line, Span},
    widgets::{
        Block, Borders, Gauge, List, ListItem, Paragraph, Wrap,
    },
    Frame,
};

use crate::app::App;
use crate::diagnostic::Status;

// Nord theme colors
const NORD0: Color = Color::Rgb(46, 52, 64);
const NORD1: Color = Color::Rgb(59, 66, 82);
const NORD3: Color = Color::Rgb(76, 86, 106);
const NORD4: Color = Color::Rgb(216, 222, 233);
const NORD6: Color = Color::Rgb(236, 239, 244);
const NORD7: Color = Color::Rgb(143, 188, 187);
const NORD8: Color = Color::Rgb(136, 192, 208);
const NORD11: Color = Color::Rgb(191, 97, 106);
const NORD13: Color = Color::Rgb(235, 203, 139);
const NORD14: Color = Color::Rgb(163, 190, 140);

pub fn ui(f: &mut Frame, app: &mut App) {
    let chunks = Layout::default()
        .direction(Direction::Vertical)
        .constraints([
            Constraint::Length(3),      // Header
            Constraint::Min(10),        // Main content
            Constraint::Length(3),      // Footer
        ])
        .split(f.area());

    render_header(f, chunks[0], app);
    render_main(f, chunks[1], app);
    render_footer(f, chunks[2]);
}

fn render_header(f: &mut Frame, area: Rect, app: &App) {
    let status_icon = match app.status.overall_status {
        Status::Healthy => "✓",
        Status::Warning => "⚠",
        Status::Error => "✗",
    };

    let status_color = match app.status.overall_status {
        Status::Healthy => NORD14,
        Status::Warning => NORD13,
        Status::Error => NORD11,
    };

    let header = Paragraph::new(Line::from(vec![
        Span::raw("🐺 "),
        Span::styled(
            "ulk Diagnostic Dashboard",
            Style::default().fg(NORD8).add_modifier(Modifier::BOLD),
        ),
        Span::raw("  "),
        Span::styled(status_icon, Style::default().fg(status_color)),
        Span::raw("  "),
        Span::styled(
            format!("{} skills detected", app.status.skills_detected),
            Style::default().fg(NORD4),
        ),
    ]))
    .block(
        Block::default()
            .borders(Borders::ALL)
            .border_style(Style::default().fg(NORD3))
            .style(Style::default().bg(NORD0)),
    )
    .alignment(Alignment::Left);

    f.render_widget(header, area);
}

fn render_main(f: &mut Frame, area: Rect, app: &App) {
    let chunks = Layout::default()
        .direction(Direction::Horizontal)
        .constraints([
            Constraint::Percentage(50),
            Constraint::Percentage(50),
        ])
        .split(area);

    render_categories(f, chunks[0], app);
    render_activity(f, chunks[1], app);
}

fn render_categories(f: &mut Frame, area: Rect, app: &App) {
    let items: Vec<ListItem> = app
        .status
        .categories
        .iter()
        .enumerate()
        .map(|(i, cat)| {
            let percentage = (cat.count as f64 / cat.max as f64) * 100.0;
            let gauge = format!(
                "{:10} {} {:3}/{:3} [{:3.0}%]",
                cat.name,
                "━".repeat((percentage / 10.0) as usize),
                cat.count,
                cat.max,
                percentage
            );

            let style = if i == app.selected_index {
                Style::default()
                    .fg(NORD8)
                    .bg(NORD1)
                    .add_modifier(Modifier::BOLD)
            } else {
                Style::default().fg(NORD4)
            };

            ListItem::new(gauge).style(style)
        })
        .collect();

    let list = List::new(items)
        .block(
            Block::default()
                .title("Skills by Category")
                .borders(Borders::ALL)
                .border_style(Style::default().fg(NORD3))
                .style(Style::default().bg(NORD0)),
        )
        .highlight_style(
            Style::default()
                .bg(NORD1)
                .add_modifier(Modifier::BOLD),
        );

    f.render_widget(list, area);
}

fn render_activity(f: &mut Frame, area: Rect, app: &App) {
    let items: Vec<ListItem> = app
        .status
        .recent_activity
        .iter()
        .map(|activity| {
            let icon = match activity.status {
                Status::Healthy => "✓",
                Status::Warning => "⚠",
                Status::Error => "✗",
            };

            let color = match activity.status {
                Status::Healthy => NORD14,
                Status::Warning => NORD13,
                Status::Error => NORD11,
            };

            let line = Line::from(vec![
                Span::styled(activity.timestamp.clone(), Style::default().fg(NORD3)),
                Span::raw("  "),
                Span::styled(icon, Style::default().fg(color)),
                Span::raw(" "),
                Span::styled(activity.message.clone(), Style::default().fg(NORD4)),
            ]);

            ListItem::new(line)
        })
        .collect();

    let list = List::new(items).block(
        Block::default()
            .title("Recent Activity")
            .borders(Borders::ALL)
            .border_style(Style::default().fg(NORD3))
            .style(Style::default().bg(NORD0)),
    );

    f.render_widget(list, area);
}

fn render_footer(f: &mut Frame, area: Rect) {
    let footer = Paragraph::new(Line::from(vec![
        Span::styled("[r]", Style::default().fg(NORD8).add_modifier(Modifier::BOLD)),
        Span::raw(" Refresh  "),
        Span::styled("[d]", Style::default().fg(NORD8).add_modifier(Modifier::BOLD)),
        Span::raw(" Details  "),
        Span::styled("[↑↓]", Style::default().fg(NORD8).add_modifier(Modifier::BOLD)),
        Span::raw(" Navigate  "),
        Span::styled("[q]", Style::default().fg(NORD8).add_modifier(Modifier::BOLD)),
        Span::raw(" Quit"),
    ]))
    .block(
        Block::default()
            .borders(Borders::ALL)
            .border_style(Style::default().fg(NORD3))
            .style(Style::default().bg(NORD0)),
    )
    .alignment(Alignment::Center);

    f.render_widget(footer, area);
}
```

---

## Build et Exécution

```bash
# Créer le projet
cargo new --bin ulk-tui
cd ulk-tui

# Copier les fichiers ci-dessus

# Build
cargo build --release

# Run
cargo run

# Ou directement
./target/release/ulk-tui
```

---

## Résultat Attendu

```
┌─────────────────────────────────────────────────────────────────┐
│ 🐺 ulk Diagnostic Dashboard  ✓  59 skills detected            │
└─────────────────────────────────────────────────────────────────┘
┌─ Skills by Category ──────────┬─ Recent Activity ───────────────┐
│                               │                                  │
│ Agents     ━━━━━━━━━━  59/59 │ 10:42  ✓ bruce invoked         │
│ Frontend   ━━━━━━━░░░   7/10 │ 10:38  ✓ spec-writer (2.3s)   │
│ Analyze    ━━━━━░░░░░   5/10 │ 10:35  ⚠ robocop: python3 err │
│ Deploy     ━━━━━░░░░░   5/10 │ 10:30  ✓ Installation OK       │
│ Test       ━━░░░░░░░░   2/10 │                                 │
│                               │                                  │
└───────────────────────────────┴──────────────────────────────────┘
┌─────────────────────────────────────────────────────────────────┐
│        [r] Refresh  [d] Details  [↑↓] Navigate  [q] Quit       │
└─────────────────────────────────────────────────────────────────┘
```

---

## Prochaines Étapes

1. **Enrichir le diagnostic** : Parser diagnostic-skills.sh output
2. **Ajouter des graphiques** : Sparklines pour l'historique
3. **Mode watch** : Auto-refresh toutes les 5s
4. **Export** : Générer des rapports Markdown
5. **Thème** : Configuration des couleurs

---

## Estimation

**Temps pour ce prototype** : 4-6 heures
**Lines of code** : ~400 lignes
**Binary size** : ~2-3 MB (release)
**Performance** : < 1ms render time

---

## Conclusion

Cet exemple montre qu'un diagnostic dashboard fonctionnel peut être créé rapidement avec Ratatui. Le code est propre, type-safe, et performant.

**Prochaine étape** : Implémenter ce prototype pour valider l'approche ! 🚀
