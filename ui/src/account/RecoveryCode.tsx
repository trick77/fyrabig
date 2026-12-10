import { useTranslation } from "react-i18next";

interface Props {
  code: string;
  // Shown after a reset: the code before it is spent.
  renewed: boolean;
  onDone: () => void;
}

// RecoveryCode shows the code the one time it exists in the clear. Nothing
// else is on the page until it is confirmed: there is no way to ask for it
// again.
export function RecoveryCode({ code, renewed, onDone }: Props) {
  const { t } = useTranslation();
  return (
    <main className="sheet">
      <h1>{t("account.recoveryCode.title")}</h1>
      {renewed && <p>{t("account.recoveryCode.renewed")}</p>}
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
