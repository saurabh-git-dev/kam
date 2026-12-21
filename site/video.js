// The video is 16 MB: load and play it only once it scrolls into view.
const promo = document.getElementById("promo")
const still = matchMedia("(prefers-reduced-motion: reduce)").matches
if (!still && "IntersectionObserver" in window) {
    new IntersectionObserver((entries, observer) => {
        if (entries.some((e) => e.isIntersecting)) {
            observer.disconnect()
            promo.play().catch(() => {})
        }
    }).observe(promo)
}
