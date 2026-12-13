"use client";

import { useCallback, useEffect, useState, useSyncExternalStore } from "react";
import { useRouter } from "nextjs-toploader/app";
import { zodResolver } from "@hookform/resolvers/zod";
import { useForm, useWatch } from "react-hook-form";
import { ArrowLeft, ArrowRight, CheckCircle2, Eye, EyeOff, Fingerprint, Loader2, LogIn, RefreshCw, ShieldCheck } from "lucide-react";
import { toast } from "sonner";
import { z } from "zod";

import { Button } from "@/components/ui/button";
import {
  Form,
  FormControl,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from "@/components/ui/form";
import { Checkbox } from "@/components/ui/checkbox";
import { Input } from "@/components/ui/input";
import {
  getCaptcha,
  getPasskeyLoginOptions,
  login as loginRequest,
  loginWithPasskey,
} from "@/api/auth";
import {
  browserSupportsWebAuthn,
  startAuthentication,
} from "@simplewebauthn/browser";
import type { PublicKeyCredentialRequestOptionsJSON } from "@simplewebauthn/browser";
import { REMEMBERED_USERNAME_KEY } from "@/types/auth";
import { ROUTES } from "@/types/route";
import { ApiError } from "@/lib/client";
import { clearQueryCache } from "@/lib/query-client";
import { useAuthStore } from "@/lib/stores";
import { useSiteConfig } from "@/hooks/use-site-config";
import type { CaptchaChallenge } from "@/api/auth";

const loginSchema = z.object({
  username: z.string().trim().min(1, "请输入账号"),
  password: z.string().min(1, "请输入密码"),
  remember: z.boolean(),
  captchaCode: z.string().trim().optional(),
});

type LoginFormValues = z.infer<typeof loginSchema>;

/** 订阅 localStorage 中“记住的账号”的跨标签页变化。 */
function subscribeRemembered(callback: () => void) {
  window.addEventListener("storage", callback);
  return () => window.removeEventListener("storage", callback);
}

/** 读取记住的账号；服务端渲染返回空字符串。 */
function readRememberedUsername() {
  if (typeof window === "undefined") return "";
  return window.localStorage.getItem(REMEMBERED_USERNAME_KEY) ?? "";
}

export function LoginForm({ redirectTo }: { redirectTo?: string } = {}) {
  const router = useRouter();
  const setSession = useAuthStore((state) => state.setSession);
  // 用 useSyncExternalStore 读取 localStorage，服务端快照为空，避免 hydration 不一致。
  const rememberedUsername = useSyncExternalStore(
    subscribeRemembered,
    readRememberedUsername,
    () => "",
  );
  const [phaseState, setPhase] = useState<"account" | "method" | "password">("account");
  const [dismissedRemembered, setDismissedRemembered] = useState(false);
  const showRemembered = Boolean(rememberedUsername) && !dismissedRemembered;
  const [showPassword, setShowPassword] = useState(false);
  const [passkeyLoading, setPasskeyLoading] = useState(false);
  const [captcha, setCaptcha] = useState<CaptchaChallenge | null>(null);
  const [captchaLoading, setCaptchaLoading] = useState(false);

  const form = useForm<LoginFormValues>({
    resolver: zodResolver(loginSchema),
    defaultValues: {
      username: "",
      password: "",
      remember: true,
      captchaCode: "",
    },
  });
  useEffect(() => {
    if (rememberedUsername && !dismissedRemembered) {
      form.setValue("username", rememberedUsername, { shouldValidate: false });
    }
  }, [rememberedUsername, dismissedRemembered, form]);

  const watchedUsername = useWatch({ control: form.control, name: "username" });
  const siteConfig = useSiteConfig();
  // 验证码和 Passkey 开关完全以 /site/config 的运行期配置为准。
  const captchaEnabled = Boolean(siteConfig.data?.captchaEnabled);
  const passkeyEnabled = Boolean(siteConfig.data?.passkeyEnabled);
  // 记住账号时先展示登录方式；配置加载后若 Passkey 关闭，直接进入密码登录。
  const phase = phaseState === "method" && siteConfig.data && !passkeyEnabled
    ? "password"
    : phaseState === "account" && showRemembered ? "method" : phaseState;

  const loadCaptcha = useCallback(async () => {
    setCaptchaLoading(true);
    try {
      setCaptcha(await getCaptcha());
    } catch (error) {
      const message =
        error instanceof ApiError ? error.message : "验证码加载失败，请稍后重试";
      toast.error("验证码加载失败", { description: message });
    } finally {
      setCaptchaLoading(false);
    }
  }, []);

  useEffect(() => {
    if (!captchaEnabled) return;
    const timer = window.setTimeout(() => {
      void loadCaptcha();
    }, 0);
    return () => window.clearTimeout(timer);
  }, [captchaEnabled, loadCaptcha]);

  const goNext = async () => {
    if (!(await form.trigger("username"))) return;
    setPhase(passkeyEnabled ? "method" : "password");
  };

  const completeLogin = (result: Awaited<ReturnType<typeof loginRequest>>, remember: boolean) => {
    // 切换账号时不能复用上一个账号的查询缓存。
    clearQueryCache();
    setSession(result);
    if (remember) {
      window.localStorage.setItem(REMEMBERED_USERNAME_KEY, result.account.username);
    } else {
      window.localStorage.removeItem(REMEMBERED_USERNAME_KEY);
    }
    if (result.account.mustChangePassword) {
      toast.warning("请先修改初始密码", {
        description: "修改密码后需要重新登录。",
      });
    } else {
      toast.success("登录成功", { description: "正在进入控制台..." });
    }
    const redirect = new URLSearchParams(window.location.search).get("redirect");
    const target = redirectTo ?? (redirect && redirect.startsWith("/") && !redirect.startsWith("//")
      ? redirect
      : ROUTES.dashboard);
    router.replace(target);
  };

  const handlePasskeyLogin = async () => {
    const username = form.getValues("username").trim();
    if (!username) {
      toast.error("请先输入账号");
      return;
    }
    if (!browserSupportsWebAuthn()) {
      toast.error("当前浏览器不支持 Passkey");
      return;
    }
    setPasskeyLoading(true);
    try {
      const options = await getPasskeyLoginOptions(username);
      const credential = await startAuthentication({
        optionsJSON: options.publicKey as unknown as PublicKeyCredentialRequestOptionsJSON,
      });
      const result = await loginWithPasskey({
        challengeId: options.challengeId,
        credential,
      });
      completeLogin(result, form.getValues("remember"));
    } catch (error) {
      const message =
        error instanceof ApiError
          ? error.message
          : error instanceof Error
            ? error.message
            : "Passkey 登录失败，请重试";
      toast.error("Passkey 登录失败", { description: message });
    } finally {
      setPasskeyLoading(false);
    }
  };

  const onSubmit = async (values: LoginFormValues) => {
    if (captchaEnabled && !captcha) {
      toast.error("验证码尚未加载", { description: "请点击验证码图片重试。" });
      return;
    }
    if (captchaEnabled && !values.captchaCode?.trim()) {
      toast.error("请输入验证码");
      return;
    }

    try {
      const result = await loginRequest({
        username: values.username.trim(),
        password: values.password,
        ...(captchaEnabled
          ? { captchaId: captcha?.captchaId, captchaCode: values.captchaCode }
          : {}),
      });
      completeLogin(result, values.remember);
    } catch (error) {
      const message =
        error instanceof ApiError ? error.message : "登录失败，请稍后重试";
      toast.error(message, { description: "登录失败，请检查后重试。" });
      if (captchaEnabled) {
        form.setValue("captchaCode", "");
        void loadCaptcha();
      }
    }
  };

  const accountSummary = (
    <div className="bg-muted/40 flex items-center justify-between gap-3 rounded-lg border px-3 py-2.5">
      <div className="flex min-w-0 items-center gap-2.5">
        <div className="bg-primary/10 text-primary flex size-8 shrink-0 items-center justify-center rounded-full">
          <CheckCircle2 className="size-4" />
        </div>
        <div className="min-w-0">
          <div className="text-muted-foreground text-[11px]">当前账号</div>
          <div className="truncate text-sm font-medium">{watchedUsername || "-"}</div>
        </div>
      </div>
      <Button
        type="button"
        variant="ghost"
        size="sm"
        onClick={() => {
          setDismissedRemembered(true);
          setPhase("account");
          form.setValue("password", "");
          form.setValue("captchaCode", "");
        }}
      >
        更改
      </Button>
    </div>
  );

  return (
    <Form {...form}>
      <form
        className="flex flex-col gap-6"
        onSubmit={(event) => {
          event.preventDefault();
          if (phase === "account") void goNext();
          else if (phase === "password") void form.handleSubmit(onSubmit)();
        }}
        noValidate
      >
        <div className="space-y-2">
          <div className="text-muted-foreground inline-flex items-center gap-1.5 rounded-full border px-2.5 py-1 text-[11px] font-medium">
            <ShieldCheck className="size-3.5" />
            安全登录
          </div>
          <h1 className="text-2xl font-semibold tracking-tight">
            {phase === "account" ? "登录" : phase === "method" ? "选择登录方式" : "输入密码"}
          </h1>
          <p className="text-muted-foreground text-sm leading-6">
            {phase === "account"
              ? "先输入账号，再选择密码或 Passkey 登录。"
              : phase === "method"
                ? `使用 ${watchedUsername || "-"} 继续。`
                : `使用 ${watchedUsername || "-"} 登录。`}
          </p>
        </div>

        {phase === "account" ? (
          <div className="grid gap-4">
            <FormField
              control={form.control}
              name="username"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>账号</FormLabel>
                  <FormControl>
                    <Input
                      autoComplete="username"
                      placeholder="请输入账号"
                      autoFocus
                      {...field}
                      onChange={(event) => {
                        field.onChange(event);
                        setDismissedRemembered(true);
                        form.setValue("password", "");
                        form.setValue("captchaCode", "");
                      }}
                    />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />
            <Button type="submit" size="lg" className="w-full">
              继续 <ArrowRight className="size-4" />
            </Button>
          </div>
        ) : (
          <div className="grid gap-5">
            {accountSummary}

            {phase === "method" ? (
              <div className="grid gap-3">
                <Button
                  type="button"
                  size="lg"
                  className="w-full"
                  onClick={() => setPhase("password")}
                >
                  <LogIn className="size-4" />
                  使用密码登录
                </Button>
                {passkeyEnabled ? (
                  <Button
                    type="button"
                    size="lg"
                    variant="outline"
                    className="w-full"
                    disabled={passkeyLoading}
                    onClick={() => void handlePasskeyLogin()}
                  >
                    {passkeyLoading ? <Loader2 className="size-4 animate-spin" /> : <Fingerprint className="size-4" />}
                    {passkeyLoading ? "验证中..." : "使用 Passkey 登录"}
                  </Button>
                ) : null}
              </div>
            ) : (
              <div className="grid gap-5">
                <FormField
                  control={form.control}
                  name="password"
                  render={({ field }) => (
                    <FormItem>
                      <div className="flex items-center justify-between">
                        <FormLabel>密码</FormLabel>
                        <span className="text-muted-foreground text-xs">忘记密码？可联系管理员重置</span>
                      </div>
                      <div className="relative">
                        <FormControl>
                          <Input
                            type={showPassword ? "text" : "password"}
                            autoComplete="current-password"
                            placeholder="请输入密码"
                            autoFocus
                            className="pr-10"
                            {...field}
                          />
                        </FormControl>
                        <Button
                          type="button"
                          variant="ghost"
                          size="icon"
                          tabIndex={-1}
                          className="text-muted-foreground hover:text-foreground absolute top-1/2 right-1 size-7 -translate-y-1/2"
                          aria-label={showPassword ? "隐藏密码" : "显示密码"}
                          onClick={() => setShowPassword((value) => !value)}
                        >
                          {showPassword ? <EyeOff className="size-3.5" /> : <Eye className="size-3.5" />}
                        </Button>
                      </div>
                      <FormMessage />
                    </FormItem>
                  )}
                />

                {captchaEnabled && (
                  <FormField
                    control={form.control}
                    name="captchaCode"
                    render={({ field }) => (
                      <FormItem>
                        <FormLabel>验证码</FormLabel>
                        <div className="flex items-center gap-2">
                          <FormControl>
                            <Input autoComplete="off" placeholder="请输入验证码" maxLength={8} {...field} />
                          </FormControl>
                          <button
                            type="button"
                            onClick={() => void loadCaptcha()}
                            disabled={captchaLoading}
                            aria-label="刷新验证码"
                            className="border-input bg-muted/40 hover:bg-muted flex h-9 w-[120px] shrink-0 items-center justify-center overflow-hidden rounded-md border transition-colors disabled:opacity-60"
                          >
                            {captcha ? (
                              // eslint-disable-next-line @next/next/no-img-element
                              <img src={captcha.image} alt="登录验证码" className="h-full w-full object-cover" />
                            ) : (
                              <RefreshCw className={`text-muted-foreground size-4 ${captchaLoading ? "animate-spin" : ""}`} />
                            )}
                          </button>
                        </div>
                        <FormMessage />
                      </FormItem>
                    )}
                  />
                )}

                <FormField
                  control={form.control}
                  name="remember"
                  render={({ field }) => (
                    <FormItem className="flex flex-row items-center gap-2 space-y-0">
                      <FormControl>
                        <Checkbox checked={field.value} onCheckedChange={(checked) => field.onChange(checked === true)} />
                      </FormControl>
                      <FormLabel className="text-muted-foreground cursor-pointer font-normal">记住账号</FormLabel>
                    </FormItem>
                  )}
                />

                <Button
                  type="submit"
                  size="lg"
                  className="w-full"
                  disabled={form.formState.isSubmitting}
                >
                  {form.formState.isSubmitting ? <Loader2 className="size-4 animate-spin" /> : <LogIn className="size-4" />}
                  {form.formState.isSubmitting ? "登录中..." : "密码登录"}
                </Button>

                {passkeyEnabled ? (
                  <button
                    type="button"
                    className="text-muted-foreground hover:text-foreground inline-flex items-center justify-center gap-1 text-xs"
                    onClick={() => setPhase("method")}
                  >
                    <ArrowLeft className="size-3.5" />
                    选择其他登录方式
                  </button>
                ) : null}
              </div>
            )}
          </div>
        )}

        <p className="text-muted-foreground text-center text-xs leading-5">
          登录即表示你已阅读并同意平台的安全使用规范。
        </p>
      </form>
    </Form>
  );
}
