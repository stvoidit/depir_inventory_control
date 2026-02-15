import { onBeforeUnmount, onMounted } from "vue";

type callbackSSE = (ev: MessageEvent<string>) => void

export const useSEE = (cb: callbackSSE) => {
    /** SSE следит за обновлениями в каталоге */
    let sse: EventSource;
    let connectionTries = 0;
    function createEventSource() {
        sse = new EventSource("/api/events", { withCredentials: true });
        sse.addEventListener("message", cb);
        sse.addEventListener("open", function () {
            connectionTries++;
            // eslint-disable-next-line no-console
            console.info("sse opened", connectionTries);
        });
        sse.onerror = function(ev) {
            // eslint-disable-next-line no-console
            console.error(ev);
            sse.close();
            setTimeout(() => createEventSource(), 3_000);
        };
    }
    onBeforeUnmount(() => {
        // eslint-disable-next-line no-console
        console.info("unmount close sse");
        sse.close();
    });
    onMounted(createEventSource);
};
