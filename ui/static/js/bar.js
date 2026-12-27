fetch('http://192.168.0.104:5050/bars')
    .then(response => response.json())
    .then(serverData => { // 1. Изменили data на serverData
        const month = [];
        const incom = [];
        const expense = [];

        serverData.forEach(item => { // 2. Используем serverData
            month.push(item["month"]);
            incom.push(item["incom"]);
            expense.push(item["expense"]);
        });

        const chartConfigData = { // 3. Изменили data на chartConfigData для надежности
            labels: month,
            datasets: [
                {
                    label: 'Доходы',
                    data: incom,
                    borderColor: 'rgb(255, 99, 132)',
                    backgroundColor: 'rgba(255, 99, 132, 0.5)',
                },
                {
                    label: 'Расходы',
                    data: expense,
                    borderColor: 'rgb(54, 162, 235)',
                    backgroundColor: 'rgba(54, 162, 235, 0.5)',
                }
            ]
        };

        const ctx = document.getElementById('myBar'); 

        new Chart(ctx, {
            type: 'bar',
            data: chartConfigData, // 4. Передаем измененную переменную
            options: {
                responsive: true,
                scales: {
                    y: {
                        beginAtZero: true
                    }
                }
            }
        });
    })
.catch(error => console.error('Ошибка загрузки данных:', error)); // 5. Рекомендуется добавить обработку ошибок
