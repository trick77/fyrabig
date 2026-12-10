import { useState } from "react";
import { useTranslation } from "react-i18next";
import { api } from "../api";
import { passwordProblem, useAttempt } from "./check";
import { Form, Input } from "./Input";

interface Props {
  email: string;
  // To where the household stands: without a finished conversation there
  // is no menu to leave this page by.
  onBack: () => void;
  // A new recovery code, to be shown the one time it exists in the clear.
  onCode: (code: string) => void;
  // Ends the account's sessions in every browser, this one's too.
  onSignOutEverywhere: () => void;
  // The account and everything in it is gone.
  onDeleted: () => void;
}

// Account is what someone signed in can do about the sign-in itself.
export function Account({
  email,
  onBack,
  onCode,
  onSignOutEverywhere,
  onDeleted,
}: Props) {
  const { t } = useTranslation();
  const [current, setCurrent] = useState("");
  const [password, setPassword] = useState("");
  const [repeat, setRepeat] = useState("");
  const [changed, setChanged] = useState(false);
  const change = useAttempt("wrong");
  const [confirm, setConfirm] = useState("");
  const remove = useAttempt("wrong");
  const [proof, setProof] = useState("");
  const renew = useAttempt("wrong");

  const submitChange = async () => {
    setChanged(false);
    const done = await change.run(passwordProblem(password, repeat), () =>
      api.changePassword(current, password),
    );
    if (!done) return;
    setChanged(true);
    setCurrent("");
    setPassword("");
    setRepeat("");
  };
  const submitRenew = () =>
    void renew.run(null, async () => {
      const code = await api.newCode(proof);
      setProof("");
      onCode(code);
    });
  const submitRemove = () =>
    void remove.run(null, async () => {
      await api.deleteAccount(confirm);
      onDeleted();
    });

  return (
    <main className="sheet">
      <h1>{t("account.manage.title")}</h1>
      <p>{t("account.manage.as", { email })}</p>
      <p className="small">
        <button className="link" onClick={onBack}>
          {t("account.manage.back")}
        </button>
      </p>

      <section>
        <h2>{t("account.manage.change")}</h2>
        <Form
          label={t("account.manage.change")}
          problem={change.problem}
          busy={change.busy}
          go={t("account.manage.change")}
          onSubmit={() => void submitChange()}
        >
          {/* Not a field to fill in: it tells the password manager whose
              password the ones below are. */}
          <input
            type="email"
            autoComplete="username"
            value={email}
            readOnly
            hidden
          />
          <Input
            label={t("account.current")}
            type="password"
            autoComplete="current-password"
            value={current}
            onChange={setCurrent}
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
        {changed && (
          <p className="done" role="status">
            {t("account.manage.changed")}
          </p>
        )}
      </section>

      <section>
        <h2>{t("account.manage.code")}</h2>
        <p>{t("account.manage.codeText")}</p>
        <Form
          label={t("account.manage.code")}
          problem={renew.problem}
          busy={renew.busy}
          go={t("account.manage.codeGo")}
          onSubmit={submitRenew}
        >
          {/* As above: whose password this is, for the password manager. */}
          <input
            type="email"
            autoComplete="username"
            value={email}
            readOnly
            hidden
          />
          <Input
            label={t("account.manage.codePassword")}
            type="password"
            autoComplete="current-password"
            value={proof}
            onChange={setProof}
          />
        </Form>
      </section>

      <section>
        <h2>{t("account.manage.everywhere")}</h2>
        <p>{t("account.manage.everywhereText")}</p>
        <button className="go" onClick={onSignOutEverywhere}>
          {t("account.manage.everywhereGo")}
        </button>
      </section>

      <section>
        <h2>{t("account.manage.remove")}</h2>
        <p>{t("account.manage.removeText")}</p>
        <Form
          label={t("account.manage.remove")}
          problem={remove.problem}
          busy={remove.busy}
          go={t("account.manage.removeGo")}
          grave
          onSubmit={submitRemove}
        >
          <Input
            label={t("account.manage.removePassword")}
            type="password"
            autoComplete="current-password"
            value={confirm}
            onChange={setConfirm}
          />
        </Form>
      </section>
    </main>
  );
}
