function showLoading(element) {
  if (element) element.style.display = "block";
}

function hideLoading(element) {
  if (element) element.style.display = "none";
}

function showError(element, message) {
  if (element) {
    element.textContent = message;
    element.style.display = "block";
  }
}

function hideError(element) {
  if (element) {
    element.textContent = "";
    element.style.display = "none";
  }
}

function initHLS(video, token, errorBox, loadingSpinner) {
  const hls = new Hls({
    xhrSetup: function (xhr, url) {
      xhr.setRequestHeader("Authorization", `Bearer ${token}`);
    },
  });

  hls.loadSource("/stream.m3u8");
  hls.attachMedia(video);

  hls.on(Hls.Events.MANIFEST_PARSED, function () {
    console.log("Stream cargado");
    hideLoading(loadingSpinner);
    video.play().catch((error) => console.error("Error al reproducir:", error));
  });

  hls.on(Hls.Events.ERROR, function (event, data) {
    console.error("Error HLS:", data);

    if (data.fatal) {
      hls.destroy();
      hideLoading(loadingSpinner);
      switch (data.type) {
        case Hls.ErrorTypes.NETWORK_ERROR:
          showError(errorBox, "Error de red: No se pudo conectar al servidor");
          break;
        case Hls.ErrorTypes.MEDIA_ERROR:
          showError(errorBox, "Error de media");
          break;
        default:
          showError(errorBox, "Error al cargar el stream");
      }
    }
  });
}

function initNativeHLS(video, errorBox, loadingSpinner) {
  video.src = "/stream.m3u8";

  video.addEventListener("loadedmetadata", function () {
    console.log("Stream cargado (Safari)");
    hideLoading(loadingSpinner);
    video.play().catch((error) => console.error("Error al reproducir:", error));
  });

  video.addEventListener("error", function () {
    hideLoading(loadingSpinner);
    showError(errorBox, "Error al cargar el stream");
  });
}

function initPlayer() {
  const token = getToken();
  if (!token) {
    window.location.href = "index.html";
    return;
  }

  const video = document.getElementById("videoPlayer");
  const errorBox = document.getElementById("errorBox");
  const loadingSpinner = document.getElementById("loadingSpinner");

  if (!video) {
    console.error("Video element not found");
    return;
  }

  showLoading(loadingSpinner);
  hideError(errorBox);

  if (Hls.isSupported()) {
    initHLS(video, token, errorBox, loadingSpinner);
  } else if (video.canPlayType("application/vnd.apple.mpegurl")) {
    initNativeHLS(video, errorBox, loadingSpinner);
  } else {
    showError(errorBox, "Tu navegador no soporta HLS streaming");
    hideLoading(loadingSpinner);
  }
}

document.addEventListener("DOMContentLoaded", initPlayer);
