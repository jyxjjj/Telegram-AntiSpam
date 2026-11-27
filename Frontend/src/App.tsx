import { useEffect, useState } from "react"

import PrivacyPage from "./PrivacyPage"
import VerificationPage from "./VerificationPage"
import type { Stage } from "./components/VerificationStatus"
import { browserFingerprint } from "./fingerprint"

type Verification = {
    status: "pending" | "done" | "rejected" | "banned" | "expired"
    consented: boolean
    step: "turnstile" | "telegram" | "github" | "fingerprint" | "pow" | "done"
    user_id: string
    group_name: string
    challenge: string
    difficulty: number
    fingerprint: string
    score: number
    simulated_oauth: boolean
}

const activeSteps: Record<Stage, number> = {
    loading: 0,
    turnstile: 0,
    telegram: 1,
    github: 2,
    fingerprint: 3,
    pow: 4,
    submitting: 4,
    done: 5,
    error: 0,
}

export default function App() {
    return window.location.pathname === "/policies" ? <PrivacyPage /> : <VerificationApp />
}

function VerificationApp() {
    const token = new URLSearchParams(window.location.search).get("session")
    const [verification, setVerification] = useState<Verification | null>(null)
    const [progress, setProgress] = useState(0)
    const [error, setError] = useState("")
    const [working, setWorking] = useState(false)

    async function loadVerification() {
        if (!token) {
            setError("请从机器人发来的认证按钮打开此页面。")
            return
        }
        const response = await fetch(`/api/verification/${encodeURIComponent(token)}`)
        const data = await response.json()
        if (!response.ok) throw new Error(data.error)
        setVerification(data)
    }

    async function submitStep(step: Verification["step"], extra: Record<string, string> = {}) {
        setWorking(true)
        try {
            const response = await fetch(`/api/verification/${encodeURIComponent(token!)}/step`, {
                method: "POST",
                headers: { "Content-Type": "application/json" },
                body: JSON.stringify({ step, ...extra }),
            })
            const data = await response.json()
            if (!response.ok) throw new Error(data.error)
            setVerification(data)
        } catch (error) {
            setError(error instanceof Error ? error.message : String(error))
        } finally {
            setWorking(false)
        }
    }

    useEffect(() => {
        loadVerification().catch(error => setError(error.message))
    }, [token])

    useEffect(() => {
        if (!token || verification?.status !== "pending" || working || error) return
        const timer = window.setInterval(() => {
            loadVerification().catch(error => setError(error.message))
        }, 3000)
        return () => window.clearInterval(timer)
    }, [token, verification?.status, working, error])

    useEffect(() => {
        if (verification?.status !== "pending" || verification.step !== "fingerprint" || error) return
        let cancelled = false
        browserFingerprint().then(fingerprint => {
            if (!cancelled) submitStep("fingerprint", { fingerprint })
        }).catch(error => {
            if (!cancelled) setError(error.message)
        })
        return () => { cancelled = true }
    }, [verification?.status, verification?.step, error])

    useEffect(() => {
        if (verification?.status !== "pending" || verification.step !== "pow" || error) return
        setProgress(0)
        const worker = new Worker(new URL("./pow.worker.ts", import.meta.url), { type: "module" })
        worker.onmessage = event => {
            if (event.data.type === "progress") setProgress(event.data.progress)
            if (event.data.type === "done") {
                worker.terminate()
                setProgress(100)
                submitStep("pow", { nonce: event.data.nonce })
            }
        }
        worker.onerror = event => {
            worker.terminate()
            setError(event.message)
        }
        worker.postMessage({ challenge: verification.challenge, fingerprint: verification.fingerprint, difficulty: verification.difficulty })
        return () => worker.terminate()
    }, [verification?.status, verification?.step, error])

    let stage: Stage = "loading"
    let detail = error
    if (verification?.status === "done") {
        stage = "done"
    } else if (verification && verification.status !== "pending") {
        stage = "error"
        detail = verification.status === "banned" ? "您已被封禁，当前无法加入本群。" : "入群申请已被拒绝或失效，请重新提交申请。"
    } else if (error) {
        stage = "error"
    } else if (verification) {
        stage = working && verification.step === "pow" ? "submitting" : verification.step
    }

    return (
        <VerificationPage
            stage={stage}
            activeStep={activeSteps[stage]}
            progress={progress}
            error={detail}
            retryable={Boolean(token && error && (!verification || verification.status === "pending"))}
            working={working}
            userID={verification?.user_id}
            groupName={verification?.group_name}
            legalLinks={[{ name: "隐私政策", url: "/policies" }]}
            onContinue={() => { if (verification && !working) submitStep(verification.step) }}
            onRetry={() => {
                setError("")
                loadVerification().catch(error => setError(error.message))
            }}
        />
    )
}
