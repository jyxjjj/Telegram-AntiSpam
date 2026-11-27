import Alert from "@mui/material/Alert"
import AlertTitle from "@mui/material/AlertTitle"
import Button from "@mui/material/Button"
import CircularProgress from "@mui/material/CircularProgress"
import LinearProgress from "@mui/material/LinearProgress"
import Stack from "@mui/material/Stack"
import Slider from "@mui/material/Slider"
import Typography from "@mui/material/Typography"

import SafetyCheck from "./SafetyCheck"

export type Stage = "loading" | "turnstile" | "telegram" | "fingerprint" | "pow" | "submitting" | "done" | "error"

export default function VerificationStatus({ stage, progress, error, retryable, onContinue, onRetry, onProgressChange }: {
    stage: Stage
    progress: number
    error: string
    retryable: boolean
    onContinue: () => void
    onRetry: () => void
    onProgressChange: (progress: number) => void
}) {
    return (
        <>
            {stage === "loading" && <Busy title="正在加载" detail="请稍候。" />}

            {stage === "turnstile" && (
                <Stack spacing={3} sx={{ alignItems: "center" }}>
                    <SectionTitle title="安全检查" detail="请完成下方检查以继续。" />
                    <SafetyCheck onContinue={onContinue} />
                </Stack>
            )}

            {stage === "telegram" && (
                <Stack spacing={3} sx={{ alignItems: "center" }}>
                    <SectionTitle title="确认账号" detail="请使用加入群聊的账号继续。" />
                    <Button variant="contained" color="secondary" size="large" onClick={onContinue}>
                        确认账号
                    </Button>
                </Stack>
            )}

            {stage === "fingerprint" && <Busy title="正在验证" detail="请稍候，不要关闭页面。" />}

            {stage === "pow" && (
                <Stack spacing={2}>
                    <SectionTitle title="正在验证" detail="请稍候，不要关闭页面。" />
                    <LinearProgress variant="determinate" value={progress} />
                    <Slider
                        aria-label="验证进度"
                        value={progress}
                        step={0.1}
                        onChange={(_, value) => onProgressChange(value)}
                    />
                    <Typography variant="body2" color="text.secondary" sx={{ textAlign: "right" }}>{progress.toFixed(1)}%</Typography>
                </Stack>
            )}

            {stage === "submitting" && <Busy title="正在验证" detail="请稍候，不要关闭页面。" />}

            {stage === "done" && (
                <Alert severity="success" variant="outlined">
                    <AlertTitle>验证完成</AlertTitle>
                    现在可以关闭此页面。
                </Alert>
            )}

            {stage === "error" && (
                <Stack spacing={2}>
                    <Alert severity="error" variant="outlined">
                        <AlertTitle>验证未完成</AlertTitle>
                        {error}
                    </Alert>
                    {retryable && <Button onClick={onRetry}>重试</Button>}
                </Stack>
            )}
        </>
    )
}

function SectionTitle({ title, detail }: { title: string; detail: string }) {
    return (
        <Stack spacing={0.75} sx={{ textAlign: "center" }}>
            <Typography variant="h6">{title}</Typography>
            <Typography variant="body2" color="text.secondary">{detail}</Typography>
        </Stack>
    )
}

function Busy({ title, detail }: { title: string; detail: string }) {
    return (
        <Stack spacing={2} sx={{ alignItems: "center", py: 2 }}>
            <CircularProgress size={36} />
            <SectionTitle title={title} detail={detail} />
        </Stack>
    )
}

