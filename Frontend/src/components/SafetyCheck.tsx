import Box from "@mui/material/Box"
import Button from "@mui/material/Button"
import Checkbox from "@mui/material/Checkbox"
import FormControlLabel from "@mui/material/FormControlLabel"
import Stack from "@mui/material/Stack"
import { useState } from "react"

export default function SafetyCheck({ onContinue, working }: { onContinue: () => void, working: boolean }) {
    const [checked, setChecked] = useState(false)

    return (
        <Box sx={{ minHeight: 65 }}>
            <Stack spacing={2} sx={{ alignItems: "center" }}>
                <FormControlLabel
                    control={<Checkbox checked={checked} onChange={event => setChecked(event.target.checked)} />}
                    label="我是真人"
                />
                <Button disabled={!checked || working} onClick={onContinue}>继续</Button>
            </Stack>
        </Box>
    )
}
