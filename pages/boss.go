package pages

import (
	"fmt"
	"math"
	"math/rand"
	"strings"
	"time"

	"charm.land/bubbles/v2/progress"
	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/samber/lo"
	"github.com/samber/lo/mutable"
	"github.com/seth-shi/go-v2ex/v2/commands"
	"github.com/seth-shi/go-v2ex/v2/g"
	"github.com/seth-shi/go-v2ex/v2/messages"
	"github.com/seth-shi/go-v2ex/v2/nav"
	"github.com/seth-shi/go-v2ex/v2/styles"
)

const (
	installMaxJobs = 20
)

var (
	count         int
	runningJobs   []string
	packages      = getPackages()
	progressModel = progress.New(
		progress.WithColors(lipgloss.Color("#636e72"), lipgloss.Color("#2980b9")),
		progress.WithoutPercentage(),
	)
	_ nav.PageLife   = bossPage{}
	_ nav.TitledPage = bossPage{}
)

type bossPage struct {
	spinner spinner.Model
	scene   int // 0 = Dependency Installer, 1 = Go Test & Lint Runner
}

func newBossPage() bossPage {
	return bossPage{
		spinner: spinner.New(spinner.WithSpinner(spinner.Line)),
	}
}

func (m bossPage) WindowTitle() string {
	if m.scene == 1 {
		return "go test -race ./... — go1.26.0"
	}
	return "go mod download — go1.26.0"
}

func (m bossPage) Init() tea.Cmd {
	return m.spinner.Tick
}

func (m bossPage) OnEntering() (tea.Model, tea.Cmd) {
	w, _ := g.Window.GetSize()
	progressModel.SetWidth(max(w/2, 20))
	g.Session.HideFooter.Store(true)
	return m, commands.Post(messages.BossStartInstallPkgMsg{})
}

func (m bossPage) OnLeaving() (tea.Model, tea.Cmd) {
	g.Session.HideFooter.Store(false)
	return m, nil
}

func (m bossPage) Update(msg tea.Msg) (tea.Model, tea.Cmd) {

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		w, _ := g.Window.GetSize()
		progressModel.SetWidth(max(min(w-12, 60), 10))
		return m, nil
	case tea.KeyPressMsg:
		if msg.String() == "tab" {
			m.scene = (m.scene + 1) % 2
			return m, nil
		}
	case messages.BossStartInstallPkgMsg:
		for name := range packages {
			return m.downloadAndInstall(name)
		}
		return m, nil
	case messages.BossEndInstallPkgMsg:
		p := progressModel.Percent()
		if p > 0.99 {
			return m, tea.Batch(
				progressModel.SetPercent(0),
				commands.Post(messages.BossStartInstallPkgMsg{}),
			)
		}
		return m, tea.Batch(
			progressModel.SetPercent(p+float64(1)/float64(len(packages))),
			commands.Post(messages.BossStartInstallPkgMsg{}),
		)
	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd
	case progress.FrameMsg:
		var cmd tea.Cmd
		progressModel, cmd = progressModel.Update(msg)
		return m, cmd
	}
	return m, nil
}

func (m bossPage) View() tea.View {
	var (
		content strings.Builder
		w, h    = g.Window.GetSize()
		checked = lipgloss.NewStyle().Foreground(styles.Theme.Success).Render("✓")
	)
	panelWidth := min(max(w-4, 34), 76)
	innerWidth := max(panelWidth-6, 24)
	barWidth := max(min(innerWidth-7, 58), 10)
	progressModel.SetWidth(barWidth)
	visibleJobs := max(min(h-13, 8), 2)
	start := max(len(runningJobs)-visibleJobs, 0)

	titleText := "依赖安装程序"
	subText := "正在同步项目所需的软件包"
	sectionLabel := "最近任务"
	actionVerb := "fetching "
	doneVerb := "verified "
	if m.scene == 1 {
		titleText = "自动化测试与静态检查 (CI Runner)"
		subText = "正在执行包级竞态检测与覆盖率验证"
		sectionLabel = "执行日志"
		actionVerb = "RUN   "
		doneVerb = "PASS  "
	}

	header := joinEdges(styles.Title.Render(titleText), styles.Meta.Render("go1.26.0"), innerWidth) + "\n" + styles.Meta.Render(ansi.TruncateWc(subText, innerWidth, "…"))
	current := "准备任务…"
	if len(runningJobs) > 0 {
		current = ansi.TruncateWc(actionVerb+runningJobs[len(runningJobs)-1], max(innerWidth-6, 10), "…")
	}
	status := lipgloss.NewStyle().
		Background(styles.Theme.AccentDim).
		Padding(0, 1).
		Width(innerWidth).
		Render(m.spinner.View() + "  " + current)

	for i, name := range runningJobs[start:] {
		actualIndex := start + i
		prefix := checked
		label := doneVerb + name
		if actualIndex == len(runningJobs)-1 {
			prefix = m.spinner.View()
			label = actionVerb + name
		}
		content.WriteString(fmt.Sprintf("%s  %s", prefix, styles.Meta.Render(ansi.TruncateWc(label, max(innerWidth-4, 8), "…"))))
		if i < len(runningJobs[start:])-1 {
			content.WriteString("\n")
		}
	}
	if len(runningJobs) == 0 {
		content.WriteString(styles.Meta.Render("等待任务队列…"))
	}
	percent := fmt.Sprintf("%3.0f%%", progressModel.Percent()*100)
	progressLine := lipgloss.JoinHorizontal(lipgloss.Center, progressModel.View(), "  ", styles.Meta.Render(percent))
	body := lipgloss.JoinVertical(lipgloss.Left,
		header, "", status, "", progressLine, "",
		styles.Meta.Bold(true).Render(sectionLabel), strings.TrimSpace(content.String()),
	)
	vPad := 1
	if h < 26 {
		vPad = 0
	}
	panel := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(styles.Theme.Subtle).
		Padding(vPad, 2).
		Width(panelWidth).
		Render(body)
	return tea.NewView(fitPage(lipgloss.Place(max(w, 1), max(h, 1), lipgloss.Center, lipgloss.Center, panel), max(w, 1), max(h, 1)))
}

func (m bossPage) downloadAndInstall(pkg string) (tea.Model, tea.Cmd) {
	count++
	count = count % 100
	runningJobs = append(runningJobs, pkg)
	if len(runningJobs) > installMaxJobs {
		runningJobs = runningJobs[1:]
	}

	baseDelay := 1000.0
	slowFactor := math.Pow(1.0515, float64(count))
	delay := time.Duration(baseDelay*slowFactor) * time.Millisecond
	return m, tea.Tick(
		delay, func(t time.Time) tea.Msg {
			return messages.BossEndInstallPkgMsg(pkg)
		},
	)
}

func getPackages() map[string]bool {
	items := []string{
		"gin-gonic/gin",
		"labstack/echo",
		"goccy/go-json",
		"go-redis/redis",
		"prometheus/client_golang",
		"grpc/grpc-go",
		"stretchr/testify",
		"gorilla/mux",
		"spf13/cobra",
		"hashicorp/terraform",
		"golang/protobuf",
		"aws/aws-sdk-go",
		"docker/docker",
		"kubernetes/client-go",
		"etcd-io/etcd",
		"influxdata/influxdb",
		"elastic/go-elasticsearch",
		"pingcap/tidb",
		"cockroachdb/cockroach",
		"minio/minio",
		"nats-io/nats-server",
		"mosn.io/mosn",
		"dapr/dapr",
		"istio/istio",
		"helm/helm",
		"argoproj/argo-cd",
		"tektoncd/pipeline",
		"fluxcd/flux2",
		"prometheus/prometheus",
		"grafana/grafana",
		"jaegertracing/jaeger",
		"open-telemetry/opentelemetry-go",
		"uber-go/zap",
		"sirupsen/logrus",
		"go-kit/kit",
		"micro/micro",
		"gorilla/websocket",
		"go-playground/validator",
		"jmoiron/sqlx",
		"go-sql-driver/mysql",
		"lib/pq",
		"mattn/go-sqlite3",
		"mongodb/mongo-go-driver",
		"redis/go-redis/v9",
		"aws/aws-sdk-go-v2",
		"googleapis/google-api-go-client",
		"Azure/azure-sdk-for-go",
		"hashicorp/vault",
		"consul/consul",
		"nomadproject/nomad",
		"pulumi/pulumi",
		"terraform-providers/terraform-provider-aws",
		"go-git/go-git",
		"src-d/go-git",
		"gogs/gogs",
		"gitea/gitea",
		"drone/drone",
		"jenkins-x/jx",
		"tektoncd/cli",
		"knative/serving",
		"buildpacks/pack",
		"containerd/containerd",
		"cri-o/cri-o",
		"opencontainers/runc",
		"helm/chartmuseum",
		"fluxcd/helm-controller",
		"prometheus/node_exporter",
		"prometheus/alertmanager",
		"thanos-io/thanos",
		"cortexproject/cortex",
		"grafana/loki",
		"influxdata/telegraf",
		"trivy/trivy",
		"aquasecurity/trivy",
		"anchore/syft",
		"wagoodman/dive",
		"hadolint/hadolint",
		"golangci/golangci-lint",
		"staticcheck/staticcheck",
		"go-critic/go-critic",
		"uber-go/goleak",
		"dvyukov/go-fuzz",
		"stretchr/objx",
		"mitchellh/mapstructure",
		"spf13/viper",
		"urfave/cli",
		"cobra-cli/cobra",
		"go-yaml/yaml",
		"pelletier/go-toml",
		"json-iterator/go",
		"modern-go/concurrent",
		"modern-go/reflect2",
		"klauspost/compress",
		"google/uuid",
		"hashicorp/golang-lru",
		"alecthomas/kingpin/v2",
		"go-openapi/spec",
		"swaggo/swag",
		"go-swagger/go-swagger",
		"grpc-ecosystem/grpc-gateway",
		"bufbuild/buf",
		"envoyproxy/protoc-gen-validate",
	}
	mutable.Shuffle(items)
	return lo.SliceToMap(
		items, func(item string) (string, bool) {
			return fmt.Sprintf(
				"%s-%d.%d.%d",
				item,
				1+rand.Intn(2),
				1+rand.Intn(30),
				1+rand.Intn(30),
			), true
		},
	)
}
