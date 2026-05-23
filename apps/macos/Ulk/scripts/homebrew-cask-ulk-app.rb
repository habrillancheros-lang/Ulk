cask "ulk-app" do
  version "PLACEHOLDER_VERSION"
  sha256 "PLACEHOLDER_SHA256"

  url "https://github.com/izo/Ulk/releases/download/macos-v#{version}/Ulk-#{version}.dmg"
  name "Ulk"
  desc "AI-assisted development toolkit companion for macOS"
  homepage "https://ulk.regrets.app"

  depends_on macos: ">= :sonoma"

  app "Ulk.app"

  zap trash: [
    "~/Library/Application Support/app.regrets.ulk",
    "~/Library/Caches/app.regrets.ulk",
    "~/Library/Preferences/app.regrets.ulk.plist",
    "~/Library/Saved Application State/app.regrets.ulk.savedState",
  ]
end
