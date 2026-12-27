import { ErrorState } from "@cendekia/ui/components/error-state";
import { Component, type ErrorInfo, type ReactNode } from "react";

import { reporter } from "~/lib/reporter";

type State = { failed: boolean };

/**
 * Each feature gets its own boundary, so an error in one feature does not take
 * down the whole app. The error is reported with its component stack.
 */
export class FeatureBoundary extends Component<
  {
    children: ReactNode;
    /** Runs before the retry renders the children again, to reload what failed. */
    onRetry?: () => void;
    /** Places the error where the children would have shown, such as inside a dialog. */
    frame?: (error: ReactNode) => ReactNode;
  },
  State
> {
  override state: State = { failed: false };

  static getDerivedStateFromError(): State {
    return { failed: true };
  }

  override componentDidCatch(error: Error, info: ErrorInfo) {
    reporter.capture(error, { componentStack: info.componentStack, source: "FeatureBoundary" });
  }

  override render() {
    if (!this.state.failed) return this.props.children;
    const error = (
      <ErrorState
        onRetry={() => {
          this.props.onRetry?.();
          this.setState({ failed: false });
        }}
      />
    );
    return this.props.frame ? this.props.frame(error) : error;
  }
}
