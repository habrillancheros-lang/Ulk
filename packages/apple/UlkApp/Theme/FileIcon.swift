import SwiftUI

extension URL {

    /// SF Symbol name for this file's type.
    var fileIcon: String {
        switch pathExtension.lowercased() {
        case "swift": return "swift"
        case "ts", "tsx", "js", "jsx": return "chevron.left.forwardslash.chevron.right"
        case "py": return "text.word.spacing"
        case "md": return "doc.richtext"
        case "json", "yml", "yaml", "toml": return "doc.badge.gearshape"
        case "html": return "globe"
        case "css": return "paintbrush"
        case "sh", "bash", "zsh": return "terminal"
        case "rs": return "gearshape"
        case "go": return "arrow.right.arrow.left"
        case "rb": return "diamond"
        case "vue": return "leaf.fill"
        case "png", "jpg", "jpeg", "gif", "svg", "webp": return "photo"
        default: return "doc"
        }
    }

    /// Color tint for this file's icon.
    var fileIconColor: Color {
        switch pathExtension.lowercased() {
        case "swift": return Nord.nord15
        case "ts", "tsx": return Nord.nord10
        case "js", "jsx": return Nord.nord13
        case "md": return Nord.nord8
        case "json", "yml", "yaml", "toml": return Nord.nord14
        case "html": return Nord.nord11
        case "css": return Nord.nord7
        case "py": return Nord.nord13
        case "sh", "bash", "zsh": return Nord.nord14
        default: return Nord.nord3
        }
    }

    /// Display label for the file type.
    var fileLanguage: String {
        switch pathExtension.lowercased() {
        case "swift": return "Swift"
        case "ts", "tsx": return "TypeScript"
        case "js", "jsx": return "JavaScript"
        case "py": return "Python"
        case "md": return "Markdown"
        case "json": return "JSON"
        case "yml", "yaml": return "YAML"
        case "html": return "HTML"
        case "css": return "CSS"
        case "sh", "bash", "zsh": return "Shell"
        case "rs": return "Rust"
        case "go": return "Go"
        case "rb": return "Ruby"
        case "vue": return "Vue"
        case "toml": return "TOML"
        case "xml": return "XML"
        case "sql": return "SQL"
        default: return pathExtension.uppercased()
        }
    }
}
