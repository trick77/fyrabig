import { useState } from "react";
import { useTranslation } from "react-i18next";
import { api } from "../api";
import type { Profile } from "../entry/questions";
import { emailProblem, passwordProblem, useAttempt } from "./check";
import { Form, Input } from "./Input";

interface Props {
  // The conversation as it stands in this browser: it goes to the server
  // with the account.
  profile: Profile;
  // The account is open; code is its recovery code.
  onDone: (code: string) => void;
  onSignIn: () => void;
}

// Register closes the conversation of someone without an account: what was
// answered is kept only once there is one.
export function Register({ profile, onDone, onSignIn }: Props) {
  const { t } = useTranslation();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [repeat, setRepeat] = useState("");
  const { busy, problem, run } = useAttempt("closed");
  const submit = () =>
    void run(
      emailProblem(email) ?? passwordProblem(password, repeat),
      async () => onDone(await api.register(email, password, profile)),
    );
  return (
    <>
      <p className="bot q" data-lead>
        {t("account.register.lead", { name: profile.answers.name })}
      </p>
      <p className="bot">{t("account.register.why")}</p>
      <div className="ctl">
        <Form
          label={t("account.register.go")}
          problem={problem}
          busy={busy}
          go={t("account.register.go")}
          onSubmit={submit}
        >
          <Input
            label={t("account.email")}
            type="email"
            autoComplete="username"
            value={email}
            onChange={setEmail}
            hint={t("account.register.noMail")}
          />
          <Input
            label={t("account.password")}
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
        {problem === "taken" && (
          <p className="small">
            <button className="link" onClick={onSignIn}>
              {t("account.signIn")}
            </button>
          </p>
        )}
      </div>
    </>
  );
}
