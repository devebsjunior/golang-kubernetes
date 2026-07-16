package controllers
import (
    "net/http"
    "gollang-kuber/models"
    "gollang-kuber/repositories"
    "github.com/labstack/echo/v4"
)
type ContaController struct {
    repo repositories.ContaRepository
}
func NovoContaController(repo repositories.ContaRepository) *ContaController {
    return &ContaController{repo: repo}
}
 func (ctrl *ContaController) CriarConta(c echo.Context) error {
    var cc models.ContaCorrente
     
    if err := c.Bind(&cc); err != nil {
        return c.JSON(http.StatusBadRequest, map[string]string{"error": "JSON inválido"})
    }

    if err := ctrl.repo.Create(&cc); err != nil {
        return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
    }

    return c.JSON(http.StatusCreated, cc)
}

func (ctrl *ContaController) ListarContas(c echo.Context) error {
    contas, err := ctrl.repo.FindAll()
    if err != nil {
        return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
    }

    return c.JSON(http.StatusOK, contas)
}