package main

import (
	"context"
	"flag"
	"github.com/robfig/cron/v3"
	"github.com/spf13/pflag"
	rpclientset "gitlab.alibaba-inc.com/cos/unified-resource-api/client/clientset/versioned"
	rpinformers "gitlab.alibaba-inc.com/cos/unified-resource-api/client/informers/externalversions"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/uuid"
	"k8s.io/autoscaler/vertical-pod-autoscaler/common"
	vpa_clientset "k8s.io/autoscaler/vertical-pod-autoscaler/pkg/client/clientset/versioned"
	vpinformers "k8s.io/autoscaler/vertical-pod-autoscaler/pkg/client/informers/externalversions"
	kube_client "k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/cache"
	"k8s.io/client-go/tools/leaderelection"
	"k8s.io/client-go/tools/leaderelection/resourcelock"
	kube_flag "k8s.io/component-base/cli/flag"
	componentbaseconfig "k8s.io/component-base/config"
	componentbaseoptions "k8s.io/component-base/config/options"
	log "k8s.io/klog/v2"
	recommenders "k8s.io/kubernetes/autoscaler/vertical-pod-autoscaler/pkg/alibabacloud/recommenders/resourceprofile/logic"
	"k8s.io/kubernetes/autoscaler/vertical-pod-autoscaler/pkg/alibabacloud/recommenders/resourceprofile/utils"
	"os"
	"os/signal"
	"syscall"
	"time"
)

// 采用监听模式自动生成包含监听resource profile的vpa对象。
var (
	recommenderName         = flag.String("recommender-name", "resource-profile-recommender", "Name of the recommender to use")
	recommenderInterval     = flag.Duration("recommender-interval", 1*time.Minute, "Interval between two consecutive recommendations")
	recommenderCronSchedule = flag.String("recommender-cron-schedule", "0 30 3 * * *", "Cron expression for recommender")
	recommenderCronTimeZone = flag.String("recommender-cron-timezone", "Asia/Shanghai", "Cron timezone for recommender")
	testMode                = flag.Bool("test-mode", false, "Whether to run in test mode")
)

const (
	defaultLeaseDuration = 15 * time.Second
	defaultRenewDeadline = 10 * time.Second
	defaultRetryPeriod   = 2 * time.Second
	defaultResyncPeriod  = 10 * time.Minute
)

func defaultLeaderElectionConfiguration() componentbaseconfig.LeaderElectionConfiguration {
	return componentbaseconfig.LeaderElectionConfiguration{
		LeaderElect:   false,
		LeaseDuration: metav1.Duration{Duration: defaultLeaseDuration},
		RenewDeadline: metav1.Duration{Duration: defaultRenewDeadline},
		RetryPeriod:   metav1.Duration{Duration: defaultRetryPeriod},
		ResourceLock:  resourcelock.LeasesResourceLock,
		// This was changed from "vpa-recommender" to avoid conflicts with managed VPA deployments.
		ResourceName:      "resource-profile-recommender-lease",
		ResourceNamespace: metav1.NamespaceSystem,
	}
}

func main() {
	commonFlags := common.InitCommonFlags()
	//commonFlags.KubeConfig = filepath.Join(homedir.HomeDir(), ".kube", "config") // 本地运行

	log.InitFlags(nil)
	common.InitLoggingFlags()

	leaderElection := defaultLeaderElectionConfiguration()
	componentbaseoptions.BindLeaderElectionFlags(&leaderElection, pflag.CommandLine)

	kube_flag.InitFlags()
	log.V(1).InfoS("Vertical Pod Autoscaler Resource Profile Recommender", "version", common.VerticalPodAutoscalerVersion(), "recommenderName", *recommenderName)

	if len(commonFlags.VpaObjectNamespace) > 0 && len(commonFlags.IgnoredVpaObjectNamespaces) > 0 {
		log.ErrorS(nil, "--vpa-object-namespace and --ignored-vpa-object-namespaces are mutually exclusive and can't be set together.")
		os.Exit(255)
	}

	if !leaderElection.LeaderElect {
		log.Info("Running in non-leader election mode")
		run(commonFlags)
	} else {
		id, err := os.Hostname()
		if err != nil {
			log.ErrorS(err, "Unable to get hostname")
			os.Exit(255)
		}
		id = id + "_" + string(uuid.NewUUID())

		config := common.CreateKubeConfigOrDie(commonFlags.KubeConfig, float32(commonFlags.KubeApiQps), int(commonFlags.KubeApiBurst))
		kubeClient := kube_client.NewForConfigOrDie(config)

		lock, err := resourcelock.New(
			leaderElection.ResourceLock,
			leaderElection.ResourceNamespace,
			leaderElection.ResourceName,
			kubeClient.CoreV1(),
			kubeClient.CoordinationV1(),
			resourcelock.ResourceLockConfig{
				Identity: id,
			},
		)
		if err != nil {
			log.ErrorS(err, "Unable to create leader election lock")
			os.Exit(255)
		}

		leaderelection.RunOrDie(context.TODO(), leaderelection.LeaderElectionConfig{
			Lock:            lock,
			LeaseDuration:   leaderElection.LeaseDuration.Duration,
			RenewDeadline:   leaderElection.RenewDeadline.Duration,
			RetryPeriod:     leaderElection.RetryPeriod.Duration,
			ReleaseOnCancel: true,
			Callbacks: leaderelection.LeaderCallbacks{
				OnStartedLeading: func(_ context.Context) {
					run(commonFlags)
				},
				OnStoppedLeading: func() {
					log.Fatal("lost master")
				},
			},
		})
	}
}

func run(commonFlag *common.CommonFlags) {
	// Create a stop channel that will be used to signal shutdown
	stopCh := make(chan struct{})
	defer close(stopCh)

	config := common.CreateKubeConfigOrDie(commonFlag.KubeConfig, float32(commonFlag.KubeApiQps), int(commonFlag.KubeApiBurst))
	vpaClient := vpa_clientset.NewForConfigOrDie(config)
	rpClient := rpclientset.NewForConfigOrDie(config)
	vpaFactory := vpinformers.NewSharedInformerFactory(vpaClient, defaultResyncPeriod)
	rpFactory := rpinformers.NewSharedInformerFactory(rpClient, defaultResyncPeriod)

	// 注册 VPA 和 CRD 的 Informer
	vpaInformer := vpaFactory.Autoscaling().V1().VerticalPodAutoscalers()
	resourceProfileInformer := rpFactory.Autoscaling().V1alpha1().Recommendations()

	vpaInformer.Informer().SetWatchErrorHandler(func(r *cache.Reflector, err error) {
		log.Errorf("VPA Informer Watch failed: %v", err)
	})
	resourceProfileInformer.Informer().SetWatchErrorHandler(func(r *cache.Reflector, err error) {
		log.Errorf("Recommendation Informer Watch failed: %v", err)
	})

	go rpFactory.Start(stopCh)
	go vpaFactory.Start(stopCh)

	// 等待缓存同步
	if !cache.WaitForCacheSync(stopCh,
		vpaInformer.Informer().HasSynced,
		resourceProfileInformer.Informer().HasSynced,
	) {
		log.Errorf("Failed to wait")
		return
	}

	vpaLister := vpaInformer.Lister()
	rpLister := resourceProfileInformer.Lister()

	recommender := recommenders.NewRecommender(
		vpaClient,
		vpaLister,
		rpClient,
		rpLister,
	)

	loc, locErr := time.LoadLocation(*recommenderCronTimeZone)
	if locErr != nil {
		log.Fatalf("Failed to load timezone %s, because of %v", *recommenderCronTimeZone, locErr)
	}

	c := cron.New(
		cron.WithLocation(loc),
		cron.WithSeconds())

	if !*testMode {
		if err := utils.ValidateCronScheduleAtLeastDaily(*recommenderCronSchedule); err != nil {
			log.Fatalf("Invalid cron schedule %s, because of %v", *recommenderCronSchedule, err)
		}
	}

	_, cronErr := c.AddFunc(*recommenderCronSchedule, recommender.RunOnce)
	if cronErr != nil {
		log.Fatalf("Failed to add cron job, because of %v", cronErr)
	}
	log.Infof("Added cron job with schedule: %s in timezone: %s", *recommenderCronSchedule, *recommenderCronTimeZone)

	c.Start()
	log.Info("Cron scheduler started.")

	// 等待终止信号
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	<-sigCh

	log.Info("Shutting down cron scheduler...")
	ctx := c.Stop()
	<-ctx.Done()
	log.Info("Cron scheduler stopped gracefully.")
}
