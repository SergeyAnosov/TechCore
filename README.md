# 📦 Go + PostgreSQL Docker Project

Проект на Go с базой данных PostgreSQL, упакованный в Docker-контейнеры с помощью `docker-compose`.

---

## 🚀 старт

1. **Клонируйте проект**
   ```bash
   git clone https://github.com/SergeyAnosov/TechCore.git
   cd TechCore
   
2. **Запустите приложение**
    ```bash
   docker-compose up --build
   
3. **Откройте в браузере**
    ```bash
   http://localhost:8000   
4. **Остановить приложение**
    ```bash
   docker-compose down     
5. **Очистка данных БД**
    
При повторном запуске данные о входе в систему будут сохраняться.
При необходимости очистить данные, после удаления контейнера выполнить:
    
    docker volume rm techcore_postgres_data

