export {}

self.onmessage = async (event: MessageEvent<{ challenge: string, fingerprint: string, difficulty: number }>) => {
    const { challenge, fingerprint, difficulty } = event.data
    const encoder = new TextEncoder()
    for (let nonce = 0; ; nonce++) {
        const digest = new Uint8Array(await crypto.subtle.digest("SHA-256", encoder.encode(`${challenge}:${fingerprint}:${nonce}`)))
        let valid = true
        for (let bit = 0; bit < difficulty; bit++) {
            if ((digest[Math.floor(bit / 8)] & (1 << (7 - bit % 8))) !== 0) {
                valid = false
                break
            }
        }
        if (valid) {
            self.postMessage({ type: "done", nonce: String(nonce) })
            return
        }
        if (nonce % 256 === 0) {
            self.postMessage({ type: "progress", progress: Math.min(99, (1 - Math.exp(-(nonce + 1) / 2 ** difficulty)) * 100) })
        }
    }
}
