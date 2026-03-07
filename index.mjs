(() => {
  const wk0 = new Worker("worker.js");

  const button = document.getElementById("eval");
  const cel = document.getElementById("cel");
  const input = document.getElementById("input");

  const output = document.getElementById("output");

  let taskCounter = 0;

  wk0.onmessage = (evt) => {
    const { data } = evt || {};
    const { type } = data || {};

    switch (type) {
      case "READY":
        (() => {
          button.disabled = false;
          cel.disabled = false;
          input.disabled = false;

          button.onclick = () => {
            wk0.postMessage({
              taskId: taskCounter++,
              payload: Object.freeze({
                cel: cel.value,
                input: input.value,
              }),
            });
          };
          console.info("ready to process");
        })();
        break;

      case "RESULT":
        (() => {
          const { taskId, result } = data;
          console.info(`task id: ${taskId}`);
          console.info("result:", result);
          const parsed = JSON.parse(result);
          console.info(parsed);
          output.textContent = JSON.stringify(
            parsed,
            null,
            2,
          );
        })();
        break;

      case "ERROR":
        (() => {
          const { taskId, error } = data;
          console.warn(`taskId(${taskId}): ${error}`);
        })();
        break;

      case "INFO":
        (() => {
          const { body } = data;
          console.info(body);
        })();
        break;

      default:
        break;
    }
  };
})();
