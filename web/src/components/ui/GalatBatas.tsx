import { Component, type ReactNode } from "react";
import { Tombol } from "./Tombol";

interface Props {
  children: ReactNode;
  onReset?: () => void;
}

interface State {
  terjadiGalat: boolean;
}

export class GalatBatas extends Component<Props, State> {
  state: State = { terjadiGalat: false };

  static getDerivedStateFromError(): State {
    return { terjadiGalat: true };
  }

  componentDidCatch() {
    // Sengaja tidak mencetak detail internal ke konsol produksi.
  }

  handleUlang = () => {
    this.setState({ terjadiGalat: false });
    this.props.onReset?.();
  };

  render() {
    if (this.state.terjadiGalat) {
      return (
        <div
          role="alert"
          className="mx-auto my-8 max-w-md rounded-xl border border-red-200 bg-[var(--color-permukaan)] p-6 text-center"
        >
          <h2 className="text-base font-semibold text-[var(--color-teks)]">
            Terjadi kendala tampilan
          </h2>
          <p className="mt-1.5 text-sm text-[var(--color-teks-sekunder)]">
            Halaman mengalami gangguan sementara. Silakan muat ulang bagian ini.
          </p>
          <div className="mt-4">
            <Tombol onClick={this.handleUlang}>Muat ulang</Tombol>
          </div>
        </div>
      );
    }
    return this.props.children;
  }
}
