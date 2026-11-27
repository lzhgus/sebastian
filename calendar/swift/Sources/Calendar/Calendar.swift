import CoreGraphics
import EventKit
import Foundation

// The implementation of package calendar on macOS, with EventKit. This Swift
// module is named Calendar, so Foundation's type is written
// Foundation.Calendar here.

func makeStore() throws -> any Store { EventKitStore() }

final class EventKitStore: Store {
    private let store = EKEventStore()

    func events(from: String, to: String) async throws -> [Event] {
        let cal = Foundation.Calendar.current
        guard let start = Self.day(from), let last = Self.day(to),
              let end = cal.date(byAdding: .day, value: 1, to: last)
        else { throw CalendarError.invalidDate }
        try await requestAccess()
        let predicate = store.predicateForEvents(withStart: start, end: end, calendars: nil)
        return store.events(matching: predicate)
            .sorted { $0.compareStartDate(with: $1) == .orderedAscending }
            .map { e in
                let format = e.isAllDay ? Self.dayFormat : Self.timeFormat
                return Event(
                    title: e.title ?? "",
                    start: format.string(from: e.startDate),
                    end: format.string(from: e.endDate),
                    allDay: e.isAllDay,
                    calendar: e.calendar?.title ?? "",
                    color: Self.hex(e.calendar?.cgColor)
                )
            }
    }

    // requestAccess asks for full access to events unless the app has it,
    // which shows the system's prompt only while the user has not answered.
    private func requestAccess() async throws {
        let status = EKEventStore.authorizationStatus(for: .event)
        let granted: Bool
        if #available(macOS 14, *) {
            if status == .fullAccess { return }
            granted = try await store.requestFullAccessToEvents()
        } else {
            if status == .authorized { return }
            granted = try await store.requestAccess(to: .event)
        }
        guard granted else { throw CalendarError.accessDenied }
        // A store made before access was granted may not see the calendars.
        store.reset()
    }

    private static func formatter(_ format: String) -> DateFormatter {
        let f = DateFormatter()
        f.locale = Locale(identifier: "en_US_POSIX")
        f.calendar = Foundation.Calendar(identifier: .gregorian)
        f.timeZone = .current
        f.dateFormat = format
        return f
    }

    private static let dayFormat = formatter("yyyy-MM-dd")
    private static let timeFormat = formatter("yyyy-MM-dd'T'HH:mm")

    // day returns the start of the local day s, "2006-01-02".
    private static func day(_ s: String) -> Date? {
        guard s.count == 10, let d = dayFormat.date(from: s) else { return nil }
        return Foundation.Calendar.current.startOfDay(for: d)
    }

    // hex returns color as "#rrggbb" in sRGB, or "" without one.
    private static func hex(_ color: CGColor?) -> String {
        guard let color,
              let space = CGColorSpace(name: CGColorSpace.sRGB),
              let rgb = color.converted(to: space, intent: .defaultIntent, options: nil),
              let c = rgb.components, c.count >= 3
        else { return "" }
        let byte = { (v: CGFloat) in Int((min(max(v, 0), 1) * 255).rounded()) }
        return String(format: "#%02x%02x%02x", byte(c[0]), byte(c[1]), byte(c[2]))
    }
}
