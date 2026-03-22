package http

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"toDoList/todo"

	"github.com/gorilla/mux"
)

type HTTPHandlers struct {
	todoList *todo.List
}

func NewHTTPHandlers(todoList *todo.List) *HTTPHandlers {
	return &HTTPHandlers{todoList: todoList}
}

func (h *HTTPHandlers) HandleCreateTask(w http.ResponseWriter, r *http.Request) {
	var taskdto TaskDTO
	if err := json.NewDecoder(r.Body).Decode(&taskdto); err != nil {
		errDto := ErrorDTO{Message: err.Error(), Time: time.Now()}
		http.Error(w, errDto.toString(), http.StatusBadRequest)
		return
	}

	if err := taskdto.validForCreate(); err != nil {
		errDTO := ErrorDTO{Message: err.Error(), Time: time.Now()}
		http.Error(w, errDTO.toString(), http.StatusBadRequest)
		return
	}

	todoTask := todo.NewTask(taskdto.Title, taskdto.Description)
	if err := h.todoList.AddTask(todoTask); err != nil {
		errDto := ErrorDTO{Message: err.Error(), Time: time.Now()}
		if errors.Is(err, todo.ErrTaskAlreadyExists) {
			http.Error(w, errDto.toString(), http.StatusConflict)
		} else {
			http.Error(w, errDto.toString(), http.StatusInternalServerError)
		}
		return
	}

	response, err := json.MarshalIndent(todoTask, "", "    ")
	if err != nil {
		panic(err)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if _, err := w.Write(response); err != nil {
		fmt.Println("failed to write http response: ", err)
	}
}

func (h *HTTPHandlers) HandleGetTask(w http.ResponseWriter, r *http.Request) {
	title := mux.Vars(r)["title"]
	task, err := h.todoList.GetTask(title)

	if err != nil {
		errDto := ErrorDTO{Message: err.Error(), Time: time.Now()}
		if errors.Is(err, todo.ErrTaskNotFound) {
			http.Error(w, errDto.toString(), http.StatusNotFound)
		} else {
			http.Error(w, errDto.toString(), http.StatusInternalServerError)
		}
		return
	}

	response, err := json.MarshalIndent(task, "", "    ")
	if err != nil {
		panic(err)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write(response); err != nil {
		fmt.Println("Failed during sending the task to http server:", err)
	}
}

func (h *HTTPHandlers) HandleGetAllTasks(w http.ResponseWriter, r *http.Request) {
	task := h.todoList.ListTasks()
	response, err := json.MarshalIndent(task, "", "    ")
	if err != nil {
		panic(err)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write(response); err != nil {
		fmt.Println("failed to write http response:", err)
	}
}

func (h *HTTPHandlers) HandleGetAllUncompletedTasks(w http.ResponseWriter, r *http.Request) {
	uncompletedTasks := h.todoList.ListUnCompletedTasks()
	response, err := json.MarshalIndent(uncompletedTasks, "", "    ")
	if err != nil {
		panic(err)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write(response); err != nil {
		fmt.Println("failed to write http response:", err)
	}
}

func (h *HTTPHandlers) HandleGetAllCompletedTasks(w http.ResponseWriter, r *http.Request) {
	completedTasks := h.todoList.ListCompletedTasks()
	response, err := json.MarshalIndent(completedTasks, "", "    ")
	if err != nil {
		panic(err)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write(response); err != nil {
		fmt.Println("failed to write http response:", err)
	}
}

func (h *HTTPHandlers) HandleCompleteTask(w http.ResponseWriter, r *http.Request) {
	var completeDto CompleteDTO
	if err := json.NewDecoder(r.Body).Decode(&completeDto); err != nil {
		errDto := ErrorDTO{Message: err.Error(), Time: time.Now()}
		http.Error(w, errDto.toString(), http.StatusBadRequest)
		return
	}

	title := mux.Vars(r)["title"]

	if completeDto.Complete {
		if err := h.todoList.CompleteTask(title); err != nil {
			errDto := ErrorDTO{Message: err.Error(), Time: time.Now()}
			if errors.Is(err, todo.ErrTaskNotFound) {
				http.Error(w, errDto.toString(), http.StatusNotFound)
			} else {
				http.Error(w, errDto.toString(), http.StatusInternalServerError)
			}
			return
		}
	} else {
		if err := h.todoList.UnCompleteTask(title); err != nil {
			errDto := ErrorDTO{Message: err.Error(), Time: time.Now()}
			if errors.Is(err, todo.ErrTaskNotFound) {
				http.Error(w, errDto.toString(), http.StatusNotFound)
			} else {
				http.Error(w, errDto.toString(), http.StatusInternalServerError)
			}
			return
		}
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *HTTPHandlers) HandleDeleteTask(w http.ResponseWriter, r *http.Request) {
	title := mux.Vars(r)["title"]
	if err := h.todoList.DeleteTask(title); err != nil {
		errDto := ErrorDTO{Message: err.Error(), Time: time.Now()}
		if errors.Is(err, todo.ErrTaskNotFound) {
			http.Error(w, errDto.toString(), http.StatusNotFound)
		} else {
			http.Error(w, errDto.toString(), http.StatusInternalServerError)
		}
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
