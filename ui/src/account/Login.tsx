import { useState } from "react";
import { useTranslation } from "react-i18next";
import { api } from "../api";
import { emailProblem, useAttempt } from "./check";
import { Form, Input } from "./Input";

interface Props {
  // Whether someone without an account may open one here.
  registration: boolean;
  onDone: () => void;
  onRecover: () => void;
  onConversation: () => void;
}

export function Login(props: Props) {
  const { t } = useTranslation();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const { busy, problem, run } = useAttempt("credentials");
  const submit = () =>
    void run(emailProblem(email), async () => {
      await api.signIn(email, password);
      props.onDone();
    });
  return (
    <main className="sheet">
      <h1>{t("account.login.title")}</h1>
      <Form
        label={t("account.login.title")}
        problem={problem}
        busy={busy}
        go={t("account.signIn")}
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
          label={t("account.password")}
          type="password"
          autoComplete="current-password"
          value={password}
          onChange={setPassword}
        />
      </Form>
      <p className="small">
        <button className="link" onClick={props.onRecover}>
          {t("account.login.forgot")}
        </button>
      </p>
      {props.registration ? (
        <p className="small">
          {t("account.login.fresh")}{" "}
          <button className="link" onClick={props.onConversation}>
            {t("account.login.start")}
          </button>
        </p>
      ) : (
        <p className="small">{t("account.err.closed")}</p>
      )}
    </main>
  );
}
