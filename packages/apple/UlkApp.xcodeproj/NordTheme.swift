import SwiftUI

/// Nord color theme
struct NordTheme {
    // Polar Night (dark backgrounds)
    static let nord0 = Color(hex: "#2E3440")
    static let nord1 = Color(hex: "#3B4252")
    static let nord2 = Color(hex: "#434C5E")
    static let nord3 = Color(hex: "#4C566A")
    
    // Snow Storm (light backgrounds)
    static let nord4 = Color(hex: "#D8DEE9")
    static let nord5 = Color(hex: "#E5E9F0")
    static let nord6 = Color(hex: "#ECEFF4")
    
    // Frost (blues and cyans)
    static let nord7 = Color(hex: "#8FBCBB")
    static let nord8 = Color(hex: "#88C0D0")
    static let nord9 = Color(hex: "#81A1C1")
    static let nord10 = Color(hex: "#5E81AC")
    
    // Aurora (accent colors)
    static let nord11 = Color(hex: "#BF616A") // Red
    static let nord12 = Color(hex: "#D08770") // Orange
    static let nord13 = Color(hex: "#EBCB8B") // Yellow
    static let nord14 = Color(hex: "#A3BE8C") // Green
    static let nord15 = Color(hex: "#B48EAD") // Purple
}

extension Color {
    init(hex: String) {
        let hex = hex.trimmingCharacters(in: CharacterSet.alphanumerics.inverted)
        var int: UInt64 = 0
        Scanner(string: hex).scanHexInt64(&int)
        let a, r, g, b: UInt64
        switch hex.count {
        case 3: // RGB (12-bit)
            (a, r, g, b) = (255, (int >> 8) * 17, (int >> 4 & 0xF) * 17, (int & 0xF) * 17)
        case 6: // RGB (24-bit)
            (a, r, g, b) = (255, int >> 16, int >> 8 & 0xFF, int & 0xFF)
        case 8: // ARGB (32-bit)
            (a, r, g, b) = (int >> 24, int >> 16 & 0xFF, int >> 8 & 0xFF, int & 0xFF)
        default:
            (a, r, g, b) = (255, 0, 0, 0)
        }
        self.init(
            .sRGB,
            red: Double(r) / 255,
            green: Double(g) / 255,
            blue: Double(b) / 255,
            opacity: Double(a) / 255
        )
    }
}
