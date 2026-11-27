import { useState } from "react"

import VerificationPage from "./VerificationPage"
import type { Stage } from "./components/VerificationStatus"

const activeSteps: Record<Stage, number> = {
    loading: 0,
    turnstile: 0,
    telegram: 1,
    fingerprint: 2,
    pow: 2,
    submitting: 2,
    done: 3,
    error: 0,
}

export default function App() {
    const [stage, setStage] = useState<Stage>("turnstile")
    const [progress, setProgress] = useState(0)

    return (
        <VerificationPage
            stage={stage}
            activeStep={activeSteps[stage]}
            progress={progress}
            error="暂时无法完成验证，请重试。"
            retryable
            legalLinks={[]}
            onStageChange={setStage}
            onProgressChange={setProgress}
            onContinue={() => setStage(stage === "turnstile" ? "telegram" : "pow")}
            onRetry={() => {
                setProgress(0)
                setStage("turnstile")
            }}
        />
    )
}
