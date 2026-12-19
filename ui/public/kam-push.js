self.addEventListener("push", (event) => {
    const { title, body, path, tag } = event.data.json()
    event.waitUntil(self.registration.showNotification(title, { body, tag, data: path }))
})

self.addEventListener("notificationclick", (event) => {
    event.notification.close()
    const target = new URL(event.notification.data, self.location.origin)
    if (target.origin === self.location.origin && !target.pathname.startsWith("/api/")) {
        event.waitUntil(self.clients.openWindow(target.href))
    }
})
