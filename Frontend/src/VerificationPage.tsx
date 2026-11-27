import Box from "@mui/material/Box"
import Card from "@mui/material/Card"
import CardContent from "@mui/material/CardContent"
import Container from "@mui/material/Container"
import CssBaseline from "@mui/material/CssBaseline"
import Link from "@mui/material/Link"
import Typography from "@mui/material/Typography"
import Stack from "@mui/material/Stack"
import Step from "@mui/material/Step"
import StepLabel from "@mui/material/StepLabel"
import Stepper from "@mui/material/Stepper"
import { ThemeProvider } from "@mui/material/styles"

import VerificationStatus from "./components/VerificationStatus"
import type { Stage } from "./components/VerificationStatus"
import theme from "./theme"

const steps = ["安全检查", "Telegram", "GitHub", "浏览器", "工作量证明", "完成"]

export default function VerificationPage({ stage, activeStep, progress, error, retryable, working, userID, groupName, legalLinks, onContinue, onRetry }: {
    stage: Stage
    activeStep: number
    progress: number
    error: string
    retryable: boolean
    working: boolean
    userID?: string
    groupName?: string
    legalLinks: { name: string, url: string }[]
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
                                {userID && (
                                    <Typography sx={{ mb: 3, textAlign: "center" }}>
                                        <Link href={`tg://user?id=${userID}`}>{userID}</Link> 正在申请加入 {groupName}
                                    </Typography>
                                )}
                                <Stepper activeStep={activeStep} alternativeLabel sx={{ mb: 4, "& .MuiStepLabel-label": { fontSize: { xs: "0.625rem", sm: "0.75rem" } }, "& .MuiStep-root": { px: 0.5 } }}>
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
                                    working={working}
                                    onContinue={onContinue}
                                    onRetry={onRetry}
                                />
                            </CardContent>
                        </Card>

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

