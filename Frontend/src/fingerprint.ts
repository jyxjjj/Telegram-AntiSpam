export async function browserFingerprint(): Promise<string> {
    const canvas = document.createElement("canvas")
    canvas.width = 320
    canvas.height = 80
    const context = canvas.getContext("2d")
    if (!context) throw new Error("浏览器无法完成 Canvas 检查，请使用支持 Canvas 的浏览器。")
    context.font = "18px sans-serif"
    context.fillStyle = "#0969da"
    context.fillText("Telegram AntiSpam 🌲", 12, 36)
    const data = JSON.stringify({
        userAgent: navigator.userAgent,
        languages: navigator.languages,
        hardwareConcurrency: navigator.hardwareConcurrency,
        screen: [screen.width, screen.height, screen.colorDepth, devicePixelRatio],
        timezone: Intl.DateTimeFormat().resolvedOptions().timeZone,
        webdriver: navigator.webdriver,
        canvas: canvas.toDataURL(),
    })
    const digest = await crypto.subtle.digest("SHA-256", new TextEncoder().encode(data))
    return Array.from(new Uint8Array(digest), byte => byte.toString(16).padStart(2, "0")).join("")
}
