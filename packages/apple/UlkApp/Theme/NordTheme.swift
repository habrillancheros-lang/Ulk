import SwiftUI

/// Nord color palette. Reference: https://www.nordtheme.com/
enum Nord {
    // Polar Night
    static let nord0 = Color(hex: 0x2E3440)
    static let nord1 = Color(hex: 0x3B4252)
    static let nord2 = Color(hex: 0x434C5E)
    static let nord3 = Color(hex: 0x4C566A)
    // Snow Storm
    static let nord4 = Color(hex: 0xD8DEE9)
    static let nord5 = Color(hex: 0xE5E9F0)
    static let nord6 = Color(hex: 0xECEFF4)
    // Frost
    static let nord7 = Color(hex: 0x8FBCBB)
    static let nord8 = Color(hex: 0x88C0D0)
    static let nord9 = Color(hex: 0x81A1C1)
    static let nord10 = Color(hex: 0x5E81AC)
    // Aurora
    static let nord11 = Color(hex: 0xBF616A)
    static let nord12 = Color(hex: 0xD08770)
    static let nord13 = Color(hex: 0xEBCB8B)
    static let nord14 = Color(hex: 0xA3BE8C)
    static let nord15 = Color(hex: 0xB48EAD)
}

extension Color {
    init(hex: UInt) {
        self.init(
            .sRGB,
            red: Double((hex >> 16) & 0xFF) / 255.0,
            green: Double((hex >> 8) & 0xFF) / 255.0,
            blue: Double(hex & 0xFF) / 255.0
        )
    }
}
