import SwiftUI

/// Reusable model badge (Opus/Sonnet). Used in AgentRow and AgentDetailSheet.
struct ModelBadge: View {
    let model: AgentModel
    var size: CGFloat = 8

    private var color: Color { model == .opus ? Nord.nord15 : Nord.nord14 }

    var body: some View {
        Text(model.displayName)
            .font(.system(size: size, weight: .bold, design: .monospaced))
            .foregroundColor(color)
            .padding(.horizontal, size < 9 ? 5 : 6)
            .padding(.vertical, 2)
            .background(color.opacity(0.15))
            .cornerRadius(size < 9 ? 3 : 4)
    }
}
