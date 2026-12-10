import { useState } from "react";
import { useTranslation } from "react-i18next";
import { api } from "../api";
import { emailProblem, passwordProblem, useAttempt } from "./check";
import { Form, Input } from "./Input";

interface Props {
  // The password is set; code is the recovery code from now on.
  onDone: (code: string) => void;
  onBack: () => void;
}

// Recover sets a new password for the recovery code: the reset by mail of a
// server that sends none.
export function Recover({ onDone, onBack }: Props) {
  const { t } = useTranslation();
  const [email, setEmail] = useState("");
  const [code, setCode] = useState("");
  const [password, setPassword] = useState("");
  const [repeat, setRepeat] = useState("");
  const { busy, problem, run } = useAttempt("code");
  const submit = () =>
    void run(
      emailProblem(email) ?? passwordProblem(password, repeat),
      async () => onDone(await api.recover(email, code, password)),
    );
  return (
    <main className="sheet">
      <h1>{t("account.recover.title")}</h1>
      <p>{t("account.recover.text")}</p>
      <Form
        label={t("account.recover.title")}
        problem={problem}
        busy={busy}
        go={t("account.recover.go")}
        onSubmit={submit}
      >
        <Input
          label={t("account.email")}
          type="email"
          autoComplete="username"
          value={email}
          onChange={setEmail}
        />
        <Input
          label={t("account.code")}
          type="text"
          autoComplete="off"
          value={code}
          onChange={setCode}
        />
        <Input
          label={t("account.newPassword")}
          type="password"
          autoComplete="new-password"
          value={password}
          onChange={setPassword}
          hint={t("account.passwordRule")}
        />
        <Input
          label={t("account.repeat")}
          type="password"
          autoComplete="new-password"
          value={repeat}
          onChange={setRepeat}
        />
      </Form>
      <p className="small">
        <button className="link" onClick={onBack}>
          {t("account.recover.back")}
        </button>
      </p>
    </main>
  );
}
