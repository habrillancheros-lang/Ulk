import SwiftUI

/// Reusable model badge (Opus/Sonnet). Used in AgentRow and AgentDetailSheet.
struct ModelBadge: View {
    let model: AgentModel
    var size: CGFloat = DS.Font.micro

    private var color: Color { model == .opus ? .purple : .green }

    var body: some View {
        Text(model.displayName)
            .font(.system(size: size, weight: .bold, design: .monospaced))
            .foregroundStyle(color)
            .padding(.horizontal, DS.Spacing.xs)
            .padding(.vertical, DS.Spacing.xxs)
            .background(color.opacity(0.15))
            .cornerRadius(DS.Radius.sm)
    }
}
