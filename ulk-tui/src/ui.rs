use ratatui::{
    layout::{Alignment, Constraint, Direction, Layout, Rect},
    style::{Color, Modifier, Style},
    text::{Line, Span},
    widgets::{
        Block, Borders, List, ListItem, Paragraph,
    },
    Frame,
};

use crate::app::App;
use crate::diagnostic::Status;

// Nord theme colors - https://www.nordtheme.com/
const NORD0: Color = Color::Rgb(46, 52, 64);   // Polar Night - Background
const NORD1: Color = Color::Rgb(59, 66, 82);   // Polar Night - Selection
const NORD3: Color = Color::Rgb(76, 86, 106);  // Polar Night - Borders
const NORD4: Color = Color::Rgb(216, 222, 233); // Snow Storm - Text
const NORD8: Color = Color::Rgb(136, 192, 208); // Frost - Blue Accent
const NORD11: Color = Color::Rgb(191, 97, 106); // Aurora - Red Error
const NORD13: Color = Color::Rgb(235, 203, 139); // Aurora - Yellow Warning
const NORD14: Color = Color::Rgb(163, 190, 140); // Aurora - Green Success

/// Returns the icon and color for a given status
fn status_icon_and_color(status: &Status) -> (&'static str, Color) {
    match status {
        Status::Healthy => ("✓", NORD14),
        Status::Warning => ("⚠", NORD13),
        Status::Error => ("✗", NORD11),
    }
}

/// Main UI rendering function - splits the screen into header, main content, and footer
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

/// Renders the header with logo, status icon, and skill count
fn render_header(f: &mut Frame, area: Rect, app: &App) {
    let (status_icon, status_color) = status_icon_and_color(&app.status.overall_status);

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

/// Renders the main content area - splits horizontally into categories and activity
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

/// Renders the categories panel with progress bars and selection highlight
fn render_categories(f: &mut Frame, area: Rect, app: &App) {
    let items: Vec<ListItem> = app
        .status
        .categories
        .iter()
        .enumerate()
        .map(|(i, cat)| {
            let percentage = (cat.count as f64 / cat.max as f64) * 100.0;
            let bar_length = (percentage / 10.0) as usize;
            let gauge = format!(
                "{:10} {} {:3}/{:3} [{:3.0}%]",
                cat.name,
                "━".repeat(bar_length.min(10)),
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

/// Renders the recent activity panel with timestamped events
fn render_activity(f: &mut Frame, area: Rect, app: &App) {
    let items: Vec<ListItem> = app
        .status
        .recent_activity
        .iter()
        .map(|activity| {
            let (icon, color) = status_icon_and_color(&activity.status);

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

/// Renders the footer with keyboard shortcuts help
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
