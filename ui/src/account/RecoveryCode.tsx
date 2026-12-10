import { useTranslation } from "react-i18next";

// What a code was issued after: opening the account, a reset with the code
// before it, or asking for a new one.
export type Issued = "register" | "reset" | "request";

interface Props {
  code: string;
  after: Issued;
  onDone: () => void;
}

// RecoveryCode shows the code the one time it exists in the clear. Nothing
// else is on the page until it is confirmed: the server keeps only its hash.
export function RecoveryCode({ code, after, onDone }: Props) {
  const { t } = useTranslation();
  return (
    <main className="sheet">
      <h1>{t("account.recoveryCode.title")}</h1>
      {/* The code before it is spent: said where there was one. */}
      {after === "reset" && <p>{t("account.recoveryCode.renewed")}</p>}
      {after === "request" && <p>{t("account.recoveryCode.requested")}</p>}
      <p>{t("account.recoveryCode.text")}</p>
      <p className="code" translate="no">
        {code}
      </p>
      <p>{t("account.recoveryCode.once")}</p>
      <button className="go" onClick={onDone}>
        {t("account.recoveryCode.go")}
      </button>
    </main>
  );
}
