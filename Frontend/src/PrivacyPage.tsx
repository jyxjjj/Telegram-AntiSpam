import Card from "@mui/material/Card"
import CardContent from "@mui/material/CardContent"
import Container from "@mui/material/Container"
import CssBaseline from "@mui/material/CssBaseline"
import Link from "@mui/material/Link"
import Stack from "@mui/material/Stack"
import Typography from "@mui/material/Typography"
import { ThemeProvider } from "@mui/material/styles"

import theme from "./theme"

export default function PrivacyPage() {
    return (
        <ThemeProvider theme={theme} defaultMode="dark" modeStorageKey="theme" colorSchemeStorageKey="colorScheme" noSsr>
            <CssBaseline enableColorScheme />
            <Container maxWidth="sm" sx={{ py: { xs: 3, sm: 7 } }}>
                <Card elevation={0}>
                    <CardContent sx={{ p: { xs: 2.5, sm: 4 } }}>
                        <Stack spacing={3}>
                            <Typography variant="h5" component="h1">入群验证隐私政策</Typography>
                            <Typography>本页说明当前测试版本处理的数据。</Typography>
                            <Stack spacing={1}>
                                <Typography variant="h6" component="h2">Telegram 入群申请</Typography>
                                <Typography>服务接收 Telegram 发送的完整入群申请，并保存至运行日志。其中包括用户 UID、用户名、姓名、语言、个人简介、申请时间及目标群信息，具体以 Telegram 实际提供的字段为准。</Typography>
                                <Typography>这些数据用于测试入群验证、核对申请资料和排查接收问题。</Typography>
                                <Typography>服务会查询您是否有 Telegram 头像，结合姓名、用户名、个人简介和会员身份计算风险分。测试群内会展示您的 UID、风险分和审核结果。</Typography>
                            </Stack>
                            <Stack spacing={1}>
                                <Typography variant="h6" component="h2">私聊与外部服务</Typography>
                                <Typography>机器人通过 Telegram 向申请人发送测试消息。测试期间，Webhook 请求经 Cloudflare Tunnel 转发至验证服务。</Typography>
                                <Typography>当前 Cloudflare Turnstile、Telegram OAuth、GitHub OAuth 使用测试流程，点击后通过，不向这些认证服务提交登录资料。AI 建议使用测试结果，不向外部模型发送您的资料。</Typography>
                                <Typography>验证通过后，机器人会批准入群申请。管理员也可以通过群内按钮拒绝申请或封禁用户。</Typography>
                            </Stack>
                            <Stack spacing={1}>
                                <Typography variant="h6" component="h2">浏览器存储</Typography>
                                <Typography>页面使用浏览器本地存储保存主题和配色偏好。</Typography>
                                <Typography>浏览器会读取语言、屏幕、时区、浏览器信息和 Canvas 绘制结果，在本地计算 SHA-256 摘要。摘要发送至验证服务并用于工作量证明校验，原始浏览器信息不随验证请求发送。</Typography>
                                <Typography>页面从 Google Fonts 加载字体，您的浏览器会向该服务发送字体请求。</Typography>
                            </Stack>
                            <Stack spacing={1}>
                                <Typography variant="h6" component="h2">保存与删除</Typography>
                                <Typography>测试日志由服务运营者保留和管理，当前没有自动删除期限。如需了解或删除您的测试数据，请联系测试群管理员。</Typography>
                                <Typography>验证会话、浏览器摘要和验证进度保存在服务内存中，服务停止后清除。同意操作及管理员操作的 Telegram 更新也会写入测试日志。</Typography>
                            </Stack>
                            <Link href="/verify">返回验证页面</Link>
                        </Stack>
                    </CardContent>
                </Card>
            </Container>
        </ThemeProvider>
    )
}
