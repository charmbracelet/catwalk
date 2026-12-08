declare module "*.elm" {
  export const Elm: {
    Main: {
      init: (options: {
        node: HTMLElement | null;
        flags: {
          theme: string;
          logos: { id: string; url: string }[];
          catalog: unknown[];
        };
      }) => {
        ports: {
          saveTheme: { subscribe: (fn: (theme: string) => void) => void };
          copyToClipboard: { subscribe: (fn: (text: string) => void) => void };
          incomingFind: { send: (action: string) => void };
          incomingScroll: {
            subscribe: (
              fn: (s: {
                y: number;
                width: number;
                height: number;
                catalogTop: number;
                sticky: number;
                tableY: number;
                tableH: number;
              }) => void,
            ) => void;
            send: (s: {
              y: number;
              width: number;
              height: number;
              catalogTop: number;
              sticky: number;
              tableY: number;
              tableH: number;
            }) => void;
          };
        };
      };
    };
  };
}
