# The iPhone's widgets and pushes

The Swift files are written and type-checked, but no target in `Runner.xcodeproj` uses them yet. Once, in Xcode with the Apple team chosen:

1. Open `ios/Runner.xcworkspace`. File > New > Target > Widget Extension, product name `PostMovoWidget`, no Live Activity, no configuration intent, embed in Runner. Its bundle ID becomes `com.postmovo.app.PostMovoWidget`; set its iOS version to 15.0.
2. Delete the Swift files and the `Info.plist` Xcode made. Add `PostMovoWidget.swift` and `en.lproj/Localizable.strings` of this folder to the new target only, and set the target's "Info.plist File" to `PostMovoWidget/Info.plist`.
3. Signing & Capabilities, on **both** Runner and PostMovoWidget: App Groups with `group.com.postmovo.app`. The name also stands in `PostMovoWidget.swift` and in `lib/features/widget/today_widget.dart`.
4. Runner only: Push Notifications, and Background Modes with Remote notifications (`Info.plist` has the mode already).
5. Runner > Build Phases: move "Embed Foundation Extensions" above "Thin Binary", or the build reports a cycle.
6. Give the extension the version of the app: set `MARKETING_VERSION` to `$(FLUTTER_BUILD_NAME)` and `CURRENT_PROJECT_VERSION` to `$(FLUTTER_BUILD_NUMBER)`, and base its configurations on `Flutter/Debug.xcconfig` and `Flutter/Release.xcconfig`.
7. Run on an iPhone, sign in, add both widgets, tap a post, a free time and the plus.
