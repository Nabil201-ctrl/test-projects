using System.Collections.Concurrent;

var builder = WebApplication.CreateBuilder(args);

// Add services to the container.
// Learn more about configuring Swagger/OpenAPI at https://aka.ms/aspnetcore/swashbuckle
builder.Services.AddEndpointsApiExplorer();
builder.Services.AddSwaggerGen();

var app = builder.Build();

var tasks = new ConcurrentDictionary<int, TaskItem>();
var nextTaskId = 0;

// Configure the HTTP request pipeline.
if (app.Environment.IsDevelopment())
{
    app.UseSwagger();
    app.UseSwaggerUI();
}

app.UseHttpsRedirection();

app.MapGet("/health", () => Results.Ok(new { status = "ok", service = "deplogram-dotnet-fixture" }));

app.MapGet("/api/tasks", (bool? completed) =>
{
    var result = tasks.Values
        .Where(task => completed is null || task.Completed == completed)
        .OrderBy(task => task.Id)
        .ToArray();
    return Results.Ok(result);
});

app.MapGet("/api/tasks/{id:int}", (int id) =>
    tasks.TryGetValue(id, out var task) ? Results.Ok(task) : Results.NotFound());

app.MapPost("/api/tasks", (CreateTask request) =>
{
    var title = request.Title?.Trim();
    if (string.IsNullOrWhiteSpace(title) || title.Length > 120)
        return Results.BadRequest(new { error = "Title is required and must be at most 120 characters." });

    var id = Interlocked.Increment(ref nextTaskId);
    var task = new TaskItem(id, title, false, DateTimeOffset.UtcNow);
    tasks[id] = task;
    return Results.Created($"/api/tasks/{id}", task);
});

app.MapPatch("/api/tasks/{id:int}", (int id, UpdateTask request) =>
{
    if (!tasks.TryGetValue(id, out var existing)) return Results.NotFound();
    var updated = existing with { Completed = request.Completed };
    tasks[id] = updated;
    return Results.Ok(updated);
});

app.MapDelete("/api/tasks/{id:int}", (int id) =>
    tasks.TryRemove(id, out _) ? Results.NoContent() : Results.NotFound());

var summaries = new[]
{
    "Freezing", "Bracing", "Chilly", "Cool", "Mild", "Warm", "Balmy", "Hot", "Sweltering", "Scorching"
};

app.MapGet("/weatherforecast", () =>
{
    var forecast =  Enumerable.Range(1, 5).Select(index =>
        new WeatherForecast
        (
            DateOnly.FromDateTime(DateTime.Now.AddDays(index)),
            Random.Shared.Next(-20, 55),
            summaries[Random.Shared.Next(summaries.Length)]
        ))
        .ToArray();
    return forecast;
})
.WithName("GetWeatherForecast")
.WithOpenApi();

app.Run();

record WeatherForecast(DateOnly Date, int TemperatureC, string? Summary)
{
    public int TemperatureF => 32 + (int)(TemperatureC / 0.5556);
}

record CreateTask(string? Title);
record UpdateTask(bool Completed);
record TaskItem(int Id, string Title, bool Completed, DateTimeOffset CreatedAt);
