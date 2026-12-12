package tasks

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"reflect"
	"strings"
	"sync"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/pkg/errors"
	"github.com/robfig/cron/v3"
	"go.opentelemetry.io/otel"

	"xiuadmin/internal/consts"
	"xiuadmin/internal/model/entity"
	"xiuadmin/internal/service"
)

// Task 任务结构体 内置任务
type Task struct {
	ID            string        //任务ID
	TaskType      string        //任务类型
	MethodName    string        //方法名
	Params        []interface{} //参数
	Explain       string        //任务描述
	TenantId      string        //租户编号（取任务快照，供执行日志归租）
	JobId         int64         //任务ID（sys_job 主键，为 0 表示非 sys_job 管理的任务，不记执行日志）
	JobGroup      string        //任务分组
	InvokeTarget  string        //调用目标字符串
	JobParams     string        //任务原始参数
	TriggerType   int           //触发方式（1调度触发 2手动执行）
	MisfirePolicy int           //计划执行策略（1多次执行 2执行一次）
}

type TaskOptions struct {
	Uid        string
	Payload    []byte
	Expr       *string         // 仅周期任务
	In         *time.Duration  // 仅一次性任务 当前时间的延迟
	At         *time.Time      // 仅一次性任务 指定时间
	Now        *bool           // 仅一次性任务 当前时间
	Replace    bool            // 仅一次性任务 是否替换已存在的任务
	Ctx        context.Context // 仅一次性任务
	MaxRetry   int
	Timeout    int // 限制并发堵塞超时时间
	Concurrent int // 0不限制并发 1限制并发
}
type taskInfo struct {
	entryID int
	option  TaskOptions
	run     bool
}

type Tasks struct {
	cron    *cron.Cron
	lock    sync.Mutex
	taskMap map[string]*taskInfo
}

var (
	instance *Tasks
	once     sync.Once
)

func TasksInstance(ctx context.Context) *Tasks {
	once.Do(func() {
		instance, _ = NewTasks(ctx) // Initialize only once
	})
	return instance
}

// Once 注册一个任务以运行一次。
func (tk *Tasks) Once(ctx context.Context, taskOptions TaskOptions) error {
	// return tk.worker.Once(options...)
	info := &taskInfo{
		entryID: 0,
		option:  taskOptions,
		run:     false,
	}
	spec := ""
	if taskOptions.Expr != nil && *taskOptions.Expr != "" {
		spec = *taskOptions.Expr
	} else if taskOptions.In != nil {
		spec = fmt.Sprintf("@every %s", *taskOptions.In)
	} else if taskOptions.At != nil {
		spec = fmt.Sprintf("@every %s", time.Until(*taskOptions.At).String())
	} else if taskOptions.Now != nil && *taskOptions.Now {
		go func() {
			tk.process(ctx, info)
		}()
		g.Log().Infof(ctx, "Tasks.Once end. info: %+v", info)
		return nil
	} else {
		return errors.New("expr is required")
	}
	tk.lock.Lock()
	defer tk.lock.Unlock()
	// 同一 UID 重复注册时先移除旧条目，避免残留调度重复触发。
	if old, ok := tk.taskMap[taskOptions.Uid]; ok && old.entryID > 0 {
		tk.cron.Remove(cron.EntryID(old.entryID))
	}
	entryID, err := tk.cron.AddFunc(spec, func() {
		tk.process(ctx, info)
		tk.lock.Lock()
		// 仅在当前条目仍是本次注册时才删除，避免旧回调清掉新注册。
		if current, ok := tk.taskMap[taskOptions.Uid]; ok && current == info {
			delete(tk.taskMap, taskOptions.Uid)
		}
		tk.lock.Unlock()
	})
	if err != nil {
		delete(tk.taskMap, taskOptions.Uid)
		return errors.Wrapf(err, "invalid schedule expression %q", spec)
	}
	info.entryID = int(entryID)
	tk.taskMap[taskOptions.Uid] = info
	g.Log().Infof(ctx, "Tasks.Once end. info: %+v", info)
	return nil
}

// 注册一个任务以由cron表达式运行。
func (tk *Tasks) Cron(ctx context.Context, taskOptions TaskOptions) (id string, err error) {
	spec := ""
	if taskOptions.Expr != nil && *taskOptions.Expr != "" {
		spec = *taskOptions.Expr
	} else {
		return "", errors.New("expr is required")
	}
	info := &taskInfo{
		entryID: 0,
		option:  taskOptions,
		run:     false,
	}
	tk.lock.Lock()
	defer tk.lock.Unlock()
	// 同一 UID 重复注册时先移除旧条目，避免残留调度重复触发。
	if old, ok := tk.taskMap[taskOptions.Uid]; ok && old.entryID > 0 {
		tk.cron.Remove(cron.EntryID(old.entryID))
	}
	entryID, addErr := tk.cron.AddFunc(spec, func() {
		tk.lock.Lock()
		current, ok := tk.taskMap[taskOptions.Uid]
		g.Log().Infof(ctx, "Tasks.Cron AddFunc func begin. uid: %s, spec: %s, ok: %v", taskOptions.Uid, spec, ok)
		if !ok || current != info {
			tk.lock.Unlock()
			return
		}
		tk.lock.Unlock()
		start := time.Now()
		for {
			if taskOptions.Timeout > 0 && time.Since(start) > time.Second*time.Duration(taskOptions.Timeout) {
				g.Log().Infof(ctx, "Tasks.Cron AddFunc func timeout. uid: %s, spec: %s, timeout: %d, start: %s", taskOptions.Uid, spec, taskOptions.Timeout, start.Format("2006-01-02 15:04:05"))
				return
			}
			tk.lock.Lock()
			if current.run && current.option.Concurrent == 1 {
				tk.lock.Unlock()
				time.Sleep(time.Second * 1)
				continue
			}
			current.run = true
			tk.lock.Unlock()
			break
		}
		tk.process(ctx, current)
		tk.lock.Lock()
		current.run = false
		tk.lock.Unlock()
	})
	if addErr != nil {
		delete(tk.taskMap, taskOptions.Uid)
		return "", errors.Wrapf(addErr, "invalid cron expression %q", spec)
	}
	info.entryID = int(entryID)
	tk.taskMap[taskOptions.Uid] = info
	nextTime := tk.cron.Entry(entryID).Next
	nextTimeStr := nextTime.Format("2006-01-02 15:04:05")
	sub := nextTime.Sub(time.Now())
	g.Log().Infof(ctx, "Tasks.Cron end.	entryID: %d, uid: %s, spec: %s, nextTime:%s, sub:%v", info.entryID, info.option.Uid, spec, nextTimeStr, sub)
	return gconv.String(info.entryID), nil
}

// 从任务队列中删除一个任务。
func (tk *Tasks) Remove(uid string) error {
	tk.lock.Lock()
	info, ok := tk.taskMap[uid]
	if ok {
		tk.cron.Remove(cron.EntryID(info.entryID))
		delete(tk.taskMap, uid)
	}
	tk.lock.Unlock()
	return nil
}

func (tk *Tasks) RemoveCron(entryID string) error {
	tk.lock.Lock()
	for _, info := range tk.taskMap {
		if gconv.String(info.entryID) == entryID {
			tk.cron.Remove(cron.EntryID(info.entryID))
			delete(tk.taskMap, info.option.Uid)
			break
		}
	}
	tk.lock.Unlock()
	return nil
}

func (tk Tasks) GetTask(uid string) (task *Task, err error) {
	tk.lock.Lock()
	info, ok := tk.taskMap[uid]
	if !ok {
		return nil, errors.New("task not found")
	}
	tk.lock.Unlock()

	taskRun := &Task{}

	err = json.Unmarshal(info.option.Payload, &taskRun)
	if err != nil {
		return nil, err
	}
	return taskRun, nil
}

func NewTasks(ctx context.Context) (tk *Tasks, err error) {
	defer func() {
		e := recover()
		if e != nil {
			err = errors.Errorf("%v", e)
		}
	}()
	// logger := &TaskLog{ctx: ctx}
	c := cron.New(cron.WithLocation(time.Local),
		cron.WithSeconds(),
		// cron.WithChain(cron.SkipIfStillRunning(logger)),
	)
	// w := worker.New(
	// 	worker.WithWorkerHandler(func(ctx context.Context, p worker.Payload) error {
	// 		return process(task{
	// 			ctx:     ctx,
	// 			payload: p,
	// 		})
	// 	}),
	// 	worker.WithWorkerRedisPeriodKey("TaskSchedule"),
	// )
	// if w.Error != nil {
	// 	err = errors.WithMessage(w.Error, "initialize worker failed")
	// 	return
	// }
	c.Start()
	tk = &Tasks{
		cron:    c,
		taskMap: make(map[string]*taskInfo),
	}
	g.Log().Debug(ctx, "NewTasks initialize tasks success")
	return
}

func (tk *Tasks) process(ctx context.Context, t *taskInfo) (err error) {
	g.Log().Debug(ctx, "Tasks.process payload", t.option.Payload)
	tr := otel.Tracer("task")
	_, span := tr.Start(ctx, "Task")
	defer span.End()
	var taskRun Task
	err = json.Unmarshal(t.option.Payload, &taskRun)
	if err != nil {
		return err
	}
	g.Log().Debug(ctx, "Tasks.process task", taskRun)

	start := gtime.Now()
	execErr := CallMethod(ctx, &taskRun)
	stop := gtime.Now()
	// 记录执行日志（写失败仅记文件日志，不影响任务本身）
	tk.writeJobLog(ctx, &taskRun, start, stop, execErr)
	// 一次性任务执行完成后自动停用，避免进程重启时被再次注册执行。
	if taskRun.MisfirePolicy == consts.SysJobMisfirePolicyOnce && taskRun.TriggerType == consts.SysJobLogTriggerCron && taskRun.JobId > 0 {
		if err := service.SysJob().DisableAfterOnceExecution(ctx, taskRun.JobId, taskRun.TenantId); err != nil {
			g.Log().Errorf(ctx, "Tasks.process disable once job %d error: %v", taskRun.JobId, err)
		}
	}
	if execErr != nil {
		return execErr
	}
	g.Log().Debug(ctx, "Tasks.process end. task", taskRun)
	return
}

// writeJobLog 落库定时任务执行日志；租户归属取任务快照，非 sys_job 管理的任务（JobId=0）不记录
func (tk *Tasks) writeJobLog(ctx context.Context, task *Task, start, stop *gtime.Time, execErr error) {
	if task.JobId == 0 {
		return
	}
	status := consts.SysJobLogStatusSuccess
	exception := ""
	if execErr != nil {
		status = consts.SysJobLogStatusFailed
		exception = execErr.Error()
		if len(exception) > 2000 {
			exception = exception[:2000]
		}
	}
	logEntity := entity.SysJobLog{
		TenantId:     task.TenantId,
		JobId:        task.JobId,
		JobName:      task.Explain,
		JobGroup:     task.JobGroup,
		InvokeTarget: task.InvokeTarget,
		JobParams:    task.JobParams,
		TriggerType:  task.TriggerType,
		Status:       status,
		Exception:    exception,
		StartTime:    start,
		StopTime:     stop,
		CostTime:     int64(stop.Sub(start).Milliseconds()),
	}
	if err := service.SysJobLog().RealWrite(ctx, logEntity); err != nil {
		g.Log().Errorf(ctx, "Tasks.writeJobLog error: %v", err)
	}
}

// errorType 用于识别任务方法的 error 返回值
var errorType = reflect.TypeOf((*error)(nil)).Elem()

// CallMethod 调用任务的实际方法
// 捕获任务方法内 panic；若方法声明了 error 类型返回值且非 nil，作为任务业务错误返回
func CallMethod(ctx context.Context, task *Task) (err error) {
	// 获取TaskModel的反射值
	taskValue := reflect.ValueOf(task)
	// 准备要调用的方法的参数
	var args []reflect.Value
	for _, param := range task.Params {
		if !reflect.ValueOf(param).IsValid() {
			err = errors.New("invalid parameter")
			return
		}
		args = append(args, reflect.ValueOf(param))
	}
	// 查找并执行方法
	method := taskValue.MethodByName(task.MethodName)
	if method.IsValid() {
		defer func() {
			if e := recover(); e != nil {
				err = errors.Errorf("任务执行panic: %v", e)
			}
		}()
		if method.Type().NumIn() == 0 {
			return checkTaskMethodResults(method.Call(nil))
		} else if method.Type().NumIn() != len(args) {
			err = errors.New("incorrect number of parameters")
			return
		}
		g.Log().Debug(context.Background(), "执行的任务：", task.MethodName)
		for i := 0; i < method.Type().NumIn(); i++ {
			switch method.Type().In(i).Kind() {
			case reflect.Float32:
				args[i] = reflect.ValueOf(gconv.Float32(task.Params[i]))
			case reflect.Float64:
				args[i] = reflect.ValueOf(gconv.Float64(task.Params[i]))
			case reflect.Uint64:
				args[i] = reflect.ValueOf(gconv.Uint64(task.Params[i]))
			case reflect.Int64:
				args[i] = reflect.ValueOf(gconv.Int64(task.Params[i]))
			case reflect.Int:
				args[i] = reflect.ValueOf(gconv.Int(task.Params[i]))
			case reflect.Int32:
				args[i] = reflect.ValueOf(gconv.Int32(task.Params[i]))
			case reflect.Int16:
				args[i] = reflect.ValueOf(gconv.Int16(task.Params[i]))
			case reflect.Int8:
				args[i] = reflect.ValueOf(gconv.Int8(task.Params[i]))
			case reflect.Uint:
				args[i] = reflect.ValueOf(gconv.Uint(task.Params[i]))
			case reflect.Uint32:
				args[i] = reflect.ValueOf(gconv.Uint32(task.Params[i]))
			case reflect.Uint16:
				args[i] = reflect.ValueOf(gconv.Uint16(task.Params[i]))
			case reflect.Uint8:
				args[i] = reflect.ValueOf(gconv.Uint8(task.Params[i]))
			case reflect.String:
				args[i] = reflect.ValueOf(gconv.String(task.Params[i]))
			case reflect.Bool:
				args[i] = reflect.ValueOf(gconv.Bool(task.Params[i]))
			default:
				args[i] = reflect.ValueOf(task.Params[i])
			}
		}
		if len(task.Params) > 0 {
			return checkTaskMethodResults(method.Call(args))
		}
		return checkTaskMethodResults(method.Call(nil))
	} else {
		errInfo := fmt.Sprintf("Method not found: %s", task.MethodName)
		err = errors.New(errInfo)
	}
	return
}

// checkTaskMethodResults 检查任务方法返回值，error 类型返回值非 nil 视为任务执行失败
func checkTaskMethodResults(results []reflect.Value) (err error) {
	for _, r := range results {
		if !r.IsValid() || !r.Type().Implements(errorType) {
			continue
		}
		if e, ok := r.Interface().(error); ok && e != nil {
			return e
		}
	}
	return nil
}

// UnmarshalTask 解析TaskJob，使用自定义JSON解析来处理类型问题
func UnmarshalTask(data []byte) (*Task, error) {
	var task Task
	dec := json.NewDecoder(bytes.NewReader(data))
	// 使用json.Decoder逐个解析Token，自定义解析逻辑
	for {
		t, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		// 根据Token类型处理
		switch v := t.(type) {
		case float64:
			// 如果是数字 ，检查是否可以转换为整数
			if v == float64(int64(v)) {
				// 如果可以转换为整数，则转换为int类型
				task.Params = append(task.Params, int64(v))
			} else {
				// 如果不能转换为整数，则保留为float64类型
				task.Params = append(task.Params, v)
			}
		case string, bool, nil:
			// 对于字符串、布尔和空值，直接添加到Params中
			task.Params = append(task.Params, v)
			// 可以添加更多的类型处理
		}
	}
	return &task, nil
}

// CheckFuncName 检查方法名是否存在
func (tk *Tasks) CheckFuncName(funcName string) (actualfuncName string, exists bool) {
	exist := GetInnerTaskName(funcName)
	g.Log().Debug(context.Background(), "CheckFuncName", exist)
	if exist != "" {
		return exist, true
	}
	return
}

// ParseParameters 解析参数
func (tk *Tasks) ParseParameters(parseData string) (params []interface{}, err error) {
	parts := strings.Split(parseData, "|")
	params = make([]interface{}, len(parts))
	for i, part := range parts {
		params[i] = part
	}
	return
}
