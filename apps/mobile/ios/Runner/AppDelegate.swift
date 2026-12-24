import AVFoundation
import Flutter
import Photos
import UIKit
import UserNotifications
import flutter_local_notifications

@main
@objc class AppDelegate: FlutterAppDelegate, FlutterImplicitEngineDelegate {
  private let films = DispatchQueue(label: "com.postmovo.film", qos: .userInitiated)

  override func application(
    _ application: UIApplication,
    didFinishLaunchingWithOptions launchOptions: [UIApplication.LaunchOptionsKey: Any]?
  ) -> Bool {
    // Reminders planned on the phone show and open the app through this.
    UNUserNotificationCenter.current().delegate = self
    return super.application(application, didFinishLaunchingWithOptions: launchOptions)
  }

  func didInitializeImplicitFlutterEngine(_ engineBridge: FlutterImplicitEngineBridge) {
    FlutterLocalNotificationsPlugin.setPluginRegistrantCallback { registry in
      GeneratedPluginRegistrant.register(with: registry)
    }
    GeneratedPluginRegistrant.register(with: engineBridge.pluginRegistry)
    FlutterMethodChannel(
      name: "postmovo/phone", binaryMessenger: engineBridge.applicationRegistrar.messenger()
    ).setMethodCallHandler { call, result in
      let facts = call.arguments as? [String: Any] ?? [:]
      switch call.method {
      case "keep":
        guard let path = facts["path"] as? String, let mime = facts["mime"] as? String else {
          return result(false)
        }
        keep(URL(fileURLWithPath: path), video: mime.hasPrefix("video/")) { result($0) }
      case "open":
        guard let scheme = facts["scheme"] as? String, let url = URL(string: "\(scheme)://"),
          UIApplication.shared.canOpenURL(url)
        else { return result(false) }
        UIApplication.shared.open(url) { result($0) }
      default: result(FlutterMethodNotImplemented)
      }
    }
    let channel = FlutterMethodChannel(
      name: "postmovo/film",
      binaryMessenger: engineBridge.applicationRegistrar.messenger()
    )
    channel.setMethodCallHandler { [films] call, result in
      guard call.method == "frame", let asked = call.arguments as? [String: Any] else {
        return result(FlutterMethodNotImplemented)
      }
      films.async {
        let picture = AppDelegate.frame(asked)
        DispatchQueue.main.async { result(picture.map { FlutterStandardTypedData(bytes: $0) }) }
      }
    }
  }

  /// One picture of a film as JPEG, upright, no larger than asked for.
  private static func frame(_ asked: [String: Any]) -> Data? {
    guard let film = asked["film"] as? String, let at = asked["at"] as? Int,
      let size = asked["size"] as? Int,
      let place = film.hasPrefix("/") ? URL(fileURLWithPath: film) : URL(string: film)
    else { return nil }
    let headers = asked["headers"] as? [String: String] ?? [:]
    let asset = AVURLAsset(url: place, options: ["AVURLAssetHTTPHeaderFieldsKey": headers])
    let reader = AVAssetImageGenerator(asset: asset)
    reader.appliesPreferredTrackTransform = true
    reader.maximumSize = CGSize(width: size, height: size)
    reader.requestedTimeToleranceBefore = .zero
    reader.requestedTimeToleranceAfter = .zero
    let time = CMTime(value: CMTimeValue(at), timescale: 1000)
    guard let picture = try? reader.copyCGImage(at: time, actualTime: nil) else { return nil }
    return UIImage(cgImage: picture).jpegData(compressionQuality: 0.88)
  }
}

/// Puts a file among the phone's pictures; asks only for the right to add.
private func keep(_ file: URL, video: Bool, done: @escaping (Bool) -> Void) {
  PHPhotoLibrary.requestAuthorization(for: .addOnly) { right in
    guard right == .authorized || right == .limited else {
      return DispatchQueue.main.async { done(false) }
    }
    PHPhotoLibrary.shared().performChanges {
      PHAssetCreationRequest.forAsset().addResource(
        with: video ? .video : .photo, fileURL: file, options: nil)
    } completionHandler: { ok, _ in
      DispatchQueue.main.async { done(ok) }
    }
  }
}
