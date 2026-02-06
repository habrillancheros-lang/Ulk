import SwiftUI

/// Nord color palette for consistent theming across the app.
/// Reference: https://www.nordtheme.com/
enum Nord {

    // MARK: - Polar Night (dark backgrounds)

    /// Darkest background — main window bg in dark mode
    static let nord0 = Color(hex: 0x2E3440)
    /// Slightly lighter — sidebar bg, elevated surfaces
    static let nord1 = Color(hex: 0x3B4252)
    /// Selection background, active states
    static let nord2 = Color(hex: 0x434C5E)
    /// Comments, secondary text
    static let nord3 = Color(hex: 0x4C566A)

    // MARK: - Snow Storm (light text / light mode backgrounds)

    /// Primary text on dark bg / darkest bg in light mode
    static let nord4 = Color(hex: 0xD8DEE9)
    /// Secondary text / medium bg in light mode
    static let nord5 = Color(hex: 0xE5E9F0)
    /// Brightest text / lightest bg in light mode
    static let nord6 = Color(hex: 0xECEFF4)

    // MARK: - Frost (accent blues/cyans)

    /// Frozen water — links, interactive elements
    static let nord7 = Color(hex: 0x8FBCBB)
    /// Clear ice — secondary accent
    static let nord8 = Color(hex: 0x88C0D0)
    /// Arctic water — highlights
    static let nord9 = Color(hex: 0x81A1C1)
    /// Arctic ocean — primary accent
    static let nord10 = Color(hex: 0x5E81AC)

    // MARK: - Aurora (semantic colors)

    /// Red — errors, destructive actions
    static let nord11 = Color(hex: 0xBF616A)
    /// Orange — warnings, caution
    static let nord12 = Color(hex: 0xD08770)
    /// Yellow — attention, pending
    static let nord13 = Color(hex: 0xEBCB8B)
    /// Green — success, active, running
    static let nord14 = Color(hex: 0xA3BE8C)
    /// Purple — special, opus model
    static let nord15 = Color(hex: 0xB48EAD)
}

// MARK: - Semantic Theme Colors

extension Nord {
    /// Adaptive colors that change with light/dark mode.
    enum Semantic {
        static var background: Color { Color("Background") }
        static var sidebar: Color { Color("SidebarBackground") }
        static var surface: Color { Color("Surface") }
        static var textPrimary: Color { Color("TextPrimary") }
        static var textSecondary: Color { Color("TextSecondary") }
        static var accent: Color { nord8 }
        static var accentStrong: Color { nord10 }
        static var success: Color { nord14 }
        static var warning: Color { nord13 }
        static var error: Color { nord11 }
        static var info: Color { nord9 }
    }
}

// MARK: - Color Extension

extension Color {
    init(hex: UInt, opacity: Double = 1.0) {
        self.init(
            .sRGB,
            red: Double((hex >> 16) & 0xFF) / 255.0,
            green: Double((hex >> 8) & 0xFF) / 255.0,
            blue: Double(hex & 0xFF) / 255.0,
            opacity: opacity
        )
    }
}

// MARK: - View Modifiers

struct NordCardStyle: ViewModifier {
    @Environment(\.colorScheme) var colorScheme

    func body(content: Content) -> some View {
        content
            .background(colorScheme == .dark ? Nord.nord1 : Nord.nord6)
            .cornerRadius(8)
            .shadow(
                color: Color.black.opacity(colorScheme == .dark ? 0.3 : 0.1),
                radius: 2,
                x: 0,
                y: 1
            )
    }
}

struct NordButtonStyle: ButtonStyle {
    @Environment(\.colorScheme) var colorScheme

    func makeBody(configuration: Configuration) -> some View {
        configuration.label
            .padding(.horizontal, 12)
            .padding(.vertical, 6)
            .background(
                configuration.isPressed
                    ? Nord.nord2
                    : (colorScheme == .dark ? Nord.nord1 : Nord.nord5)
            )
            .foregroundColor(colorScheme == .dark ? Nord.nord4 : Nord.nord0)
            .cornerRadius(6)
    }
}

extension View {
    func nordCard() -> some View {
        modifier(NordCardStyle())
    }
}
