import SwiftUI

// MARK: - Design Tokens
// Centralized design values for the entire app.
// All views MUST use these tokens instead of raw literals.

enum DS {

    // MARK: Spacing (4pt baseline grid)

    enum Spacing {
        static let xxxs: CGFloat = 1    // Name / subtitle pairs only
        static let xxs: CGFloat = 2     // Badge internal vertical
        static let xs: CGFloat = 4      // Tight: icon-to-label, inline elements
        static let sm: CGFloat = 8      // Compact: search bar, small sections
        static let md: CGFloat = 12     // Standard: most padding/spacing
        static let lg: CGFloat = 16     // Comfortable: section gaps, outer padding
        static let xl: CGFloat = 20     // Generous: detail sheet sections
        static let xxl: CGFloat = 24    // Spacious: major section separators
    }

    // MARK: Corner Radius

    enum Radius {
        static let sm: CGFloat = 4      // Badges, chips, small buttons
        static let md: CGFloat = 6      // Input fields, code blocks
        static let lg: CGFloat = 8      // Cards, banners, containers
        static let xl: CGFloat = 10     // Large cards, modal icons
    }

    // MARK: Font Sizes

    enum Font {
        static let heading: CGFloat = 18   // Welcome / major headings
        static let title: CGFloat = 16     // Detail sheet agent name
        static let subtitle: CGFloat = 14  // Section titles, empty state titles
        static let body: CGFloat = 13      // Primary body text
        static let code: CGFloat = 12      // Monospaced code, secondary body
        static let caption: CGFloat = 11   // Labels, toolbar text
        static let small: CGFloat = 10     // Small labels, file info
        static let tiny: CGFloat = 9       // Badges, metadata, stat counts
        static let micro: CGFloat = 8      // Chevrons, very small indicators
    }

    // MARK: Icon Sizes

    enum Icon {
        static let micro: CGFloat = 8      // Tiny chevrons
        static let tiny: CGFloat = 10      // Very small icons (git branch, tab icon)
        static let small: CGFloat = 11     // File node icons, avatar overlay
        static let caption: CGFloat = 14   // Agent row icon
        static let medium: CGFloat = 16    // Quick command icons, sidebar actions
        static let large: CGFloat = 24     // Send button
        static let accent: CGFloat = 28    // Detail sheet large icon
        static let hero: CGFloat = 48      // Empty state hero icon
    }

    // MARK: Layout

    enum Layout {
        // Sidebar
        static let sidebarMinWidth: CGFloat = 240
        static let sidebarIdealWidth: CGFloat = 280
        static let sidebarMaxWidth: CGFloat = 320

        // Main window
        static let windowMinWidth: CGFloat = 1200
        static let windowMinHeight: CGFloat = 650

        // Sheets
        static let detailSheetWidth: CGFloat = 420
        static let detailSheetHeight: CGFloat = 320
        static let settingsWidth: CGFloat = 480
        static let settingsHeight: CGFloat = 320

        // Avatars
        static let avatarSize: CGFloat = 24
        static let detailIconSize: CGFloat = 44
        static let trafficLight: CGFloat = 10
        static let statusDot: CGFloat = 8
        static let streamingDot: CGFloat = 4
        static let modifiedDot: CGFloat = 6

        // Editor
        static let gutterWidth: CGFloat = 50
        static let lineHeight: CGFloat = 18
        static let inputMinHeight: CGFloat = 36
        static let inputMaxHeight: CGFloat = 120

        // Grid
        static let quickCommandColumns = 4
        static let fileTreeIndent: CGFloat = 16
        static let iconFrame: CGFloat = 16
        static let agentIconFrame: CGFloat = 22
        static let chevronFrame: CGFloat = 12
    }
}
