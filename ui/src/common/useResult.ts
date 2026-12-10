import { useEffect, useState } from "react";

interface Result<T> {
  // What the server worked out for the profile shown; null until it is here
  // and once loading it failed.
  current: T | null;
  // An older state's result is shown while the new one is on its way.
  pending: boolean;
  failed: boolean;
  retry: () => void;
}

// useResult asks the server for what it works out from the stored profile:
// anew for every stored state, and on "try again". fetch and onNewer must
// keep their identity between renders.
export function useResult<T extends { revision: number }>(
  fetch: () => Promise<T>,
  revision: number,
  // The server holds a newer profile than the one shown here.
  onNewer: () => void,
): Result<T> {
  const [result, setResult] = useState<T | null>(null);
  const [attempt, setAttempt] = useState(0);
  // A failure belongs to the load it happened in.
  const load = `${revision}-${attempt}`;
  const [failedLoad, setFailedLoad] = useState("");
  const failed = failedLoad === load;
  useEffect(() => {
    let gone = false;
    fetch()
      .then((r) => {
        if (gone) return;
        setResult(r);
        // Another browser saved: its figures are not the ones shown here.
        if (r.revision > revision) onNewer();
      })
      .catch(() => {
        if (!gone) setFailedLoad(load);
      });
    return () => {
      gone = true;
    };
  }, [fetch, revision, load, onNewer]);
  // The result of an older state stays, dimmed, while the new one is on its
  // way: the page does not jump with every figure. Once that failed, it says
  // nothing about the figures shown and goes.
  const stale = result?.revision !== revision;
  return {
    current: stale && failed ? null : result,
    pending: stale && !failed,
    failed,
    retry: () => setAttempt((n) => n + 1),
  };
}
