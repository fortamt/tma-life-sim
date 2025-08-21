import axios from "axios";

export type ValidateResponse =
    | { ok: true; user: unknown; auth_date: number }
    | { ok: false; error: string };

const API_BASE = import.meta.env.VITE_API_BASE ?? "http://localhost:8080";

export async function validateInitData(initData: string): Promise<ValidateResponse> {
    const res = await axios.post(`${API_BASE}/api/auth/validate`, { initData }, {
        headers: { "Content-Type": "application/json" },
        timeout: 8000,
    });
    return res.data as ValidateResponse;
}
