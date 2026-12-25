declare module "*.elm" {
  export const Elm: {
    Main: {
      init: (options: {
        node: HTMLElement | null;
        flags: {
          theme: string;
          provider: string;
          search: string;
          vision: boolean;
          audio: boolean;
          view: string;
        };
      }) => {
        ports: {
          saveTheme: { subscribe: (fn: (theme: string) => void) => void };
          syncFilters: {
            subscribe: (fn: (filters: {
              provider: string;
              search: string;
              vision: boolean;
              audio: boolean;
              card: boolean;
            }) => void) => void;
          };
          copyToClipboard: { subscribe: (fn: (text: string) => void) => void };
          onViewport: {
            send: (v: {
              scrollY: number;
              width: number;
              height: number;
              catalogTop: number;
            }) => void;
          };
        };
      };
    };
  };
}
