import Box from "@mui/material/Box"
import Card from "@mui/material/Card"
import CardContent from "@mui/material/CardContent"
import Container from "@mui/material/Container"
import CssBaseline from "@mui/material/CssBaseline"
import Link from "@mui/material/Link"
import MenuItem from "@mui/material/MenuItem"
import TextField from "@mui/material/TextField"
import Stack from "@mui/material/Stack"
import Step from "@mui/material/Step"
import StepLabel from "@mui/material/StepLabel"
import Stepper from "@mui/material/Stepper"
import { ThemeProvider } from "@mui/material/styles"

import VerificationStatus from "./components/VerificationStatus"
import type { Stage } from "./components/VerificationStatus"
import theme from "./theme"

const steps = ["安全检查", "确认账号", "正在验证", "完成"]

export default function VerificationPage({ stage, activeStep, progress, error, retryable, legalLinks, onStageChange, onProgressChange, onContinue, onRetry }: {
    stage: Stage
    activeStep: number
    progress: number
    error: string
    retryable: boolean
    legalLinks: { name: string, url: string }[]
    onStageChange: (stage: Stage) => void
    onProgressChange: (progress: number) => void
    onContinue: () => void
    onRetry: () => void
}) {
    return (
        <ThemeProvider
            theme={theme}
            defaultMode="dark"
            modeStorageKey="theme"
            colorSchemeStorageKey="colorScheme"
            noSsr
        >
            <CssBaseline enableColorScheme />
            <Box sx={{
                minHeight: "100dvh",
                py: { xs: 3, sm: 7 },
                backgroundImage: "radial-gradient(circle at 12% 12%, color-mix(in srgb, var(--mui-palette-secondary-main) 15%, transparent), transparent 28rem)",
            }}>
                <Container maxWidth="sm">
                    <Stack spacing={3}>
                        <Card elevation={0} sx={{ border: 0 }}>
                            <CardContent sx={{ p: { xs: 2.5, sm: 4 }, "&:last-child": { pb: { xs: 2.5, sm: 4 } } }}>
                                <Stepper activeStep={activeStep} alternativeLabel sx={{ mb: 4 }}>
                                    {steps.map(label => (
                                        <Step key={label} completed={stage === "done" || steps.indexOf(label) < activeStep}>
                                            <StepLabel>{label}</StepLabel>
                                        </Step>
                                    ))}
                                </Stepper>

                                <VerificationStatus
                                    stage={stage}
                                    progress={progress}
                                    error={error}
                                    retryable={retryable}
                                    onContinue={onContinue}
                                    onRetry={onRetry}
                                    onProgressChange={onProgressChange}
                                />
                            </CardContent>
                        </Card>

                        <TextField
                            select
                            label="界面状态"
                            value={stage}
                            onChange={event => onStageChange(event.target.value as Stage)}
                            size="small"
                        >
                            <MenuItem value="loading">加载</MenuItem>
                            <MenuItem value="turnstile">安全检查</MenuItem>
                            <MenuItem value="telegram">确认账号</MenuItem>
                            <MenuItem value="fingerprint">等待验证</MenuItem>
                            <MenuItem value="pow">验证进度</MenuItem>
                            <MenuItem value="submitting">提交中</MenuItem>
                            <MenuItem value="done">完成</MenuItem>
                            <MenuItem value="error">错误</MenuItem>
                        </TextField>

                        {legalLinks.length > 0 && (
                            <Stack direction="row" spacing={2} sx={{ justifyContent: "center", flexWrap: "wrap" }}>
                                {legalLinks.map(link => (
                                    <Link
                                        key={`${link.name}:${link.url}`}
                                        href={link.url}
                                        target="_blank"
                                        rel="noopener noreferrer"
                                        variant="caption"
                                        color="text.secondary"
                                    >
                                        {link.name}
                                    </Link>
                                ))}
                            </Stack>
                        )}
                    </Stack>
                </Container>
            </Box>
        </ThemeProvider>
    )
}

