import SwiftUI
import WidgetKit

// The iPhone's widgets. They read what lib/features/widget/today_widget.dart left in the shared
// folder; README.md says how the extension is added to the Xcode project.

private let group = "group.com.postmovo.app"

struct Item: Decodable, Identifiable {
  let at: Double
  let text: String?
  let networks: [String]?
  let turn: Bool?
  let free: Bool?
  let path: String
  let cover: String?

  var id: String { "\(at)\(path)" }
  var date: Date { Date(timeIntervalSince1970: at / 1000) }
}

struct Today: Decodable {
  let words: [String: String]
  let signed_out: Bool?
  let items: [Item]

  static func read() -> Today? {
    guard let text = UserDefaults(suiteName: group)?.string(forKey: "today") else { return nil }
    return try? JSONDecoder().decode(Today.self, from: Data(text.utf8))
  }

  /// The rest of the day at `now`. What waits for the person stays.
  func coming(at now: Date) -> [Item] {
    items.filter {
      ($0.date >= now || $0.turn == true)
        && $0.date < Calendar.current.startOfDay(for: now).addingTimeInterval(86400)
    }
  }
}

struct Moment: TimelineEntry {
  let date: Date
  let today: Today?
}

struct Moments: TimelineProvider {
  func placeholder(in context: Context) -> Moment { Moment(date: .now, today: nil) }

  func getSnapshot(in context: Context, completion: @escaping (Moment) -> Void) {
    completion(Moment(date: .now, today: .read()))
  }

  /// One picture for now, one after each post has gone out and one at midnight.
  func getTimeline(in context: Context, completion: @escaping (Timeline<Moment>) -> Void) {
    let today = Today.read(), now = Date()
    let midnight = Calendar.current.startOfDay(for: now).addingTimeInterval(86400)
    let turns = (today?.items ?? []).map { $0.date.addingTimeInterval(1) }.filter { $0 > now }
    let dates = [now] + (turns + [midnight]).sorted()
    completion(Timeline(entries: dates.map { Moment(date: $0, today: today) }, policy: .atEnd))
  }
}

/// `homeWidget` in the address tells the app that a widget opened it.
private func door(_ path: String) -> URL {
  URL(string: "postmovo-widget://app\(path)\(path.contains("?") ? "&" : "?")homeWidget")!
}

private func shade(_ light: UInt32, _ dark: UInt32) -> Color {
  Color(
    uiColor: UIColor { look in
      let hex = look.userInterfaceStyle == .dark ? dark : light
      return UIColor(
        red: CGFloat(hex >> 16 & 255) / 255, green: CGFloat(hex >> 8 & 255) / 255,
        blue: CGFloat(hex & 255) / 255, alpha: 1)
    })
}

private let card = shade(0xFFFFFF, 0x181325)
private let ink = shade(0x17122B, 0xF6F3FF)
private let ink2 = shade(0x5F5876, 0xB3ABCB)
private let ink3 = shade(0x6B657F, 0x9A92B6)
private let brand = shade(0x612BD3, 0x7D4BF0)
private let brandInk = shade(0x612BD3, 0xB79BFF)
private let soft = shade(0xEEE7FC, 0x2C2050)

extension View {
  @ViewBuilder fileprivate func ground() -> some View {
    if #available(iOS 17, *) {
      containerBackground(card, for: .widget)
    } else {
      padding(16).frame(maxWidth: .infinity, maxHeight: .infinity).background(card)
    }
  }
}

private struct Plus: View {
  let size: CGFloat
  let label: String

  var body: some View {
    Link(destination: door("/compose")) {
      Image(systemName: "plus").font(.system(size: size * 0.45, weight: .semibold))
        .foregroundColor(.white).frame(width: size, height: size).background(Circle().fill(brand))
    }.accessibilityLabel(label)
  }
}

struct TodayView: View {
  let moment: Moment

  var body: some View {
    let items = moment.today?.coming(at: moment.date) ?? []
    let next = items.first { $0.free != true } ?? items.first
    let rest = items.filter { $0.id != next?.id }.prefix(2)
    HStack(spacing: 14) {
      if let path = next?.cover, let picture = UIImage(contentsOfFile: path) {
        Image(uiImage: picture).resizable().scaledToFill().frame(width: 92)
          .clipShape(RoundedRectangle(cornerRadius: 16))
      }
      VStack(alignment: .leading, spacing: 5) {
        HStack {
          Text(head(next)).font(.system(size: 17, weight: .bold)).foregroundColor(ink).lineLimit(1)
          Spacer(minLength: 6)
          if signedIn { Plus(size: 32, label: word("write")) }
        }
        if signedIn {
          Text(next.map(words) ?? word("none_text")).font(.system(size: 14)).foregroundColor(ink3)
            .lineLimit(1)
        }
        if let marks = next?.networks, !marks.isEmpty {
          HStack(spacing: 5) {
            ForEach(marks, id: \.self) { path in
              if let mark = UIImage(contentsOfFile: path) {
                Image(uiImage: mark).resizable().frame(width: 20, height: 20)
              }
            }
          }
        }
        ForEach(Array(rest)) { item in
          Link(destination: door(item.path)) {
            HStack(spacing: 8) {
              Circle().fill(brandInk).frame(width: 6, height: 6).padding(6)
                .background(Circle().fill(soft))
              Text(item.date, style: .time).font(.system(size: 14, weight: .semibold))
                .foregroundColor(ink)
              Text(words(item)).font(.system(size: 14)).foregroundColor(ink2).lineLimit(1)
            }
          }
        }
      }.frame(maxWidth: .infinity, alignment: .leading)
    }
    .widgetURL(door(next?.path ?? "/posts"))
    .ground()
  }

  private var signedIn: Bool { moment.today != nil && moment.today?.signed_out != true }

  private func word(_ key: String) -> String { moment.today?.words[key] ?? "" }

  private func words(_ item: Item) -> String { item.free == true ? word("free") : item.text ?? "" }

  private func head(_ next: Item?) -> String {
    guard signedIn else { return moment.today?.words["sign_in"] ?? "PostMovo" }
    guard let next else { return word("none") }
    if next.turn == true { return word("turn") }
    let time = next.date.formatted(date: .omitted, time: .shortened)
    return word("next").replacingOccurrences(of: "{time}", with: time)
  }
}

struct TodayWidget: Widget {
  var body: some WidgetConfiguration {
    StaticConfiguration(kind: "TodayWidget", provider: Moments()) { TodayView(moment: $0) }
      .configurationDisplayName("Today")
      .description("Your next posts and free slots")
      .supportedFamilies([.systemMedium])
  }
}

struct NewView: View {
  let words: [String: String]?

  // A small widget opens one page only, wherever it is tapped.
  var body: some View {
    VStack(alignment: .leading) {
      Image(systemName: "plus").font(.system(size: 20, weight: .semibold)).foregroundColor(.white)
        .frame(width: 44, height: 44).background(Circle().fill(brand))
      Spacer()
      Text(words?["write"] ?? "PostMovo").font(.system(size: 17, weight: .bold))
        .foregroundColor(ink).lineLimit(2)
    }
    .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .leading)
    .widgetURL(door("/compose"))
    .ground()
  }
}

struct NewWidget: Widget {
  var body: some WidgetConfiguration {
    StaticConfiguration(kind: "NewWidget", provider: Moments()) { NewView(words: $0.today?.words) }
      .configurationDisplayName("New post")
      .description("Start a post")
      .supportedFamilies([.systemSmall])
  }
}

@main
struct PostMovoWidgets: WidgetBundle {
  var body: some Widget {
    TodayWidget()
    NewWidget()
  }
}
