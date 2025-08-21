export function hasTelegramWebApp(): boolean {
    return Boolean((window as any)?.Telegram?.WebApp);
}
export function getInitData(): string {
    const wa = (window as any)?.Telegram?.WebApp;
    return typeof wa?.initData === "string" ? wa.initData : "";
}
