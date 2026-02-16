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
