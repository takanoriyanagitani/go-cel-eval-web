(() => {
  postMessage({
    type: "INFO",
    body: "ready to start setup.",
  });

  importScripts("wasm_exec.js");

  postMessage({
    type: "INFO",
    body: "helper js imported.",
  });

  const go = new Go();

  const url = "main.wasm";

  const presp = fetch(url);
  const presult = WebAssembly.instantiateStreaming(
    presp,
    go.importObject,
  );
  const pinstance = presult.then((res) => res.instance);

  pinstance.then((ins) => {
    postMessage({
      type: "INFO",
      body: "instance got",
    });

    go.run(ins);
    postMessage({ type: "READY" });
  });

  self.onmessage = function (evt) {
    const {
      taskId,
      payload,
      type,
    } = evt?.data || {};

    if (type === "SHUTDOWN") {
      const shutdown = globalThis?.shutdown;
      if (shutdown) shutdown();
      self.close();
      return;
    }

    const processTask = globalThis?.processTask;
    if (!processTask) {
      postMessage({
        type: "ERROR",
        taskId,
        result: null,
        error: "invalid processor",
      });
      return;
    }

    const { cel, input } = payload || {};

    postMessage({
      type: "INFO",
      body: `ready to process the task: ${taskId}`,
    });

    postMessage({ type: "INFO", body: `cel: ${cel}` });
    postMessage({ type: "INFO", body: `input: ${JSON.stringify(input)}` });

    const result = processTask(
      cel,
      input,
    );

    postMessage({
      type: "RESULT",
      taskId,
      result,
      error: null,
    });
  };
})();
