import { useEffect, useRef, useState } from "react";
import { Application, Graphics } from "pixi.js";
import { getInitData, hasTelegramWebApp } from "./lib/telegram";
import { validateInitData, type ValidateResponse } from "./lib/api";

type AuthOk = Extract<ValidateResponse, { ok: true }>;

export default function App() {
    const [serverMsg, setServerMsg] = useState<string>("—");
    const [auth, setAuth] = useState<AuthOk | null>(null);
    const [hasTg, setHasTg] = useState<boolean>(false);

    const pixiRoot = useRef<HTMLDivElement>(null);

    // Pixi v7: чистая инициализация и корректный dispose
    useEffect(() => {
        setHasTg(hasTelegramWebApp());

        const el = pixiRoot.current;
        if (!el) return;

        let app: Application | null = null;

        (async () => {
            const a = new Application({
                resizeTo: el,
                backgroundColor: 0x1b1b1b,
                antialias: true,
            });
            el.appendChild(a.view as HTMLCanvasElement);

            const g = new Graphics();
            g.beginFill(0xffffff);
            g.drawRoundedRect(0, 0, 140, 48, 10);
            g.endFill();
            g.position.set(20, 80);
            a.stage.addChild(g);

            let t = 0;
            a.ticker.add((delta) => {
                t += delta / 60;
                g.x = 20 + Math.sin(t) * 16;
            });

            app = a;
        })().catch((e) => {
            // Не роняем приложение из‑за графики
            console.error("Pixi init failed:", e);
        });

        return () => {
            if (app) {
                app.destroy(true);
                app = null;
            }
            if (el) el.innerHTML = "";
        };
    }, []);

    async function onValidate() {
        setServerMsg("Проверка…");
        setAuth(null);

        const initData = getInitData();
        if (!initData) {
            setServerMsg("Ошибка: initData пустой (запусти из Telegram)");
            return;
        }

        try {
            const res = await validateInitData(initData);
            if (res.ok) {
                setAuth(res);
                setServerMsg("OK");
            } else {
                setServerMsg(`Ошибка: ${res.error}`);
            }
        } catch (e: any) {
            setServerMsg(`Ошибка сети/сервера: ${e?.message ?? e}`);
        }
    }


    return (
        <div style={{ padding: 16, fontFamily: "system-ui, sans-serif", color: "#000000" }}>
            <h1>Life Sim — Минимальный старт</h1>
            <p><b>Ответ сервера:</b> {serverMsg}</p>
            <p><b>Telegram WebApp:</b> {hasTg ? "обнаружен" : "не обнаружен"}</p>

            <button onClick={onValidate} style={{ padding: 8 }}>
                Проверить initData на сервере
            </button>

            {auth && (
                <pre style={{ background: "#111", color: "#0f0", padding: 8, marginTop: 8, overflow: "auto" }}>
{JSON.stringify(auth, null, 2)}
        </pre>
            )}

            <hr />
            <div
                ref={pixiRoot}
                style={{ width: "100%", height: 240, border: "1px dashed #555", marginTop: 12 }}
            />
            <p style={{ opacity: 0.7 }}>Сцена PixiJS подключена и анимируется.</p>
        </div>
    );
}
