package main

import (
	"errors"
	"fmt"
	"log"
	"os"
	//"os/exec"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
	//"github.com/robert-nix/ansihtml"

	//html_utils "html"

	"net/http"

	"sp6go/html"
  "sp6go/plugins"

	"context"

	"os/signal"
	//"path/filepath"

	"syscall"

	"time"
)

func repoRoot() string {
	hdir, _ := os.UserHomeDir()
	return fmt.Sprintf("%s/repo", hdir)
}

func main() {

	// Echo instances - public and private

	// public
	e := echo.New()

	e.Static("/logos", "logos")
	e.Static("/js", "js")

	// Middleware
	e.Use(middleware.RequestLogger()) // use the RequestLogger middleware with slog logger
	e.Use(middleware.Recover())       // recover panics as errors for proper error handling

	// public routes
	//e.GET("/about", about)
	e.GET("/", main_page)
	e.GET("/examples", examples_page)
	e.GET("/components", comp_page)
	e.GET("/news", news_page)
	e.GET("/search", search_results)
	e.GET("/plugin/:name/:version", plugin_page)

	server1 := &http.Server{
		Addr:    "127.0.0.1:8888",
		Handler: e,
	}

	// Канал для перехвата критических ошибок запуска портов
	errChan := make(chan error, 2)

	// Запуск первого сервера в фоне (неблокирующий)
	go func() {
		log.Println("Start public dsci server, port :8888...")
		if err := server1.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errChan <- fmt.Errorf("public dsci server error: %w", err)
		}
	}()

	// Канал для отслеживания сигналов завершения от ОС (Ctrl+C, SIGTERM)
	stopChan := make(chan os.Signal, 1)
	signal.Notify(stopChan, os.Interrupt, syscall.SIGTERM)

	// Блокируем главный поток до первой ошибки или сигнала остановки
	select {
	case err := <-errChan:
		log.Printf("Critical server(s) run error: %v", err)
	case sig := <-stopChan:
		log.Printf("Signal recieved %v. Start Graceful Shutdown...", sig)
	}

	// Выделяем 2 секунд на плавное закрытие активных соединений
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	// Останавливаем оба сервера параллельно в горутинах
	go func() {
		if err := server1.Shutdown(ctx); err != nil {
			log.Printf("Error when try to stop public dsci server: %v", err)
		}
	}()

	// Ждем завершения таймаута контекста
	<-ctx.Done()
	log.Println("Both dsci servers successfully stopped.")
}

func main_page(c *echo.Context) error {
	return c.HTML(http.StatusOK, fmt.Sprintf("%s %s", html.Header(), html.MainPage()))
}

func examples_page(c *echo.Context) error {
	return c.HTML(http.StatusOK, fmt.Sprintf("%s %s", html.Header(), html.ExamplesPage()))
}

func comp_page(c *echo.Context) error {
	return c.HTML(http.StatusOK, fmt.Sprintf("%s %s", html.Header(), html.CompPage()))
}

func news_page(c *echo.Context) error {
  return c.HTML(http.StatusOK, fmt.Sprintf("%s %s", html.Header(), html.NewsPage()))
}

func search_results(c *echo.Context) error {
  list, err := plugins.Search(c.QueryParam("q"))
  if err != nil {
    return c.String(http.StatusInternalServerError, fmt.Sprintf("Internal error: %s", err))
  } else {

    data := ""

    cnt := len(list)

    for  _, i := range list {
      data += fmt.Sprintf(
      "<tr><td><a href=\"/plugin/%s/%s\">%s</a><br>%s</td></tr>\n",
       i.Name,
       i.Index,
       i.Name,
       i.Description,
      )
    }
    return c.HTML(
      http.StatusOK,
      fmt.Sprintf(`
   %s
   <section class="section">
    <div class="container">
      <!-- Main container -->
      <nav class="level">
        <!-- Left side -->
        <div class="level-left">
          <form action="/search" method="GET">
            <div class="level-item">
              <div class="field has-addons">
                <p class="control">
                  <input class="input" type="text" name="q" placeholder="Find a plugin">
                </p>
                <p class="control">
                  <button class="button">
                    Search
                  </button>
                </p>
              </div>
            </div>
          </form>
        </div>
        <!-- Right side -->
        <div class="level-right">
          <p class="level-item"><strong>Home</strong></p>
          <p class="level-item"><a href="/examples">Examples</a></p>
          <p class="level-item"><a href="/search?q=all">Plugins</a></p>
          <p class="level-item"><a href="/components">Components</a></p>
          <p class="level-item"><a href="/news">News</a></p>
        </div>
      </nav>
      <nav class="panel">
        <p class="panel-heading">
          Sparrow - Search Results
        </p>
        <div class="panel-block">
          <table class="table">
           %s
          <tr><td>%d found for query: %s</td></tr>
          </table>
        </div>
      </nav>
    </div>
  <section>
 </body>`,
        html.Header(), data, cnt, c.QueryParam("q")))
  }
}

func plugin_page(c *echo.Context) error {

  name := c.Param("name")
  version := c.Param("version")

  meta, err := plugins.PluginDeploy(name,version)

  if err != nil {
    return c.String(http.StatusInternalServerError, fmt.Sprintf("Internal error: %s", err))
  }

  return c.HTML(
      http.StatusOK,
      fmt.Sprintf(`
    %s
    <section class="section">
    <div class="container">
      <!-- Main container -->
      <nav class="level">
        <!-- Left side -->
        <div class="level-left">
          <form action="/search" method="GET">
            <div class="level-item">
              <div class="field has-addons">
                <p class="control">
                  <input class="input" type="text" name="q" placeholder="Find a plugin" value="%s">
                </p>
                <p class="control">
                  <button class="button">
                    Search
                  </button>
                </p>
              </div>
            </div>
          </form>
        </div>
        <!-- Right side -->
        <div class="level-right">
          <p class="level-item"><a href="/">Home</a></p>
          <p class="level-item"><a href="/examples">Examples</a></p>
          <p class="level-item"><strong>Plugins</strong></p>
          <p class="level-item"><a href="/components">Components</a></p>
          <p class="level-item"><a href="/news">News</a></p>
        </div>
      </nav>
      <nav class="panel">
        <p class="panel-heading">
          %s
        </p>
        <div class="panel-block">
          <p class="control">
            <strong>version:</strong>&nbsp;%s&nbsp;|&nbsp; 
            <strong>date:</strong>&nbsp;%s&nbsp;|&nbsp;
            <i>%s</i>&nbsp;|&nbsp;
            <a href="%s" alt="source code">source code</a>
          </p>
        </div>
        <div class="panel-block">
         <p class="content" id="data">%s</p>
        </div>
      </nav>
    </div>
  </section>
  <script>hljs.initHighlightingOnLoad();</script>
  <script type="text/javascript">
        ;(() => {
                const str = document.getElementById("data").textContent;
                var p = document.getElementById("data");
                const div = document.createElement('div');
                //div.className = 'markdown-body';
                p.innerHTML = markdown.default(str)
                //document.body.appendChild(div)
        })()
        </script>
  </script>
  </body>
</html>
  `, html.Header(), name, meta.Name, meta.Version, meta.Date, meta.Description, meta.URL, meta.Readme))
}

