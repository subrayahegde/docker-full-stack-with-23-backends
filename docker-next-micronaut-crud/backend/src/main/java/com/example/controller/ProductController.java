package com.example.controller;

import com.example.model.Product;
import com.example.repository.ProductRepository;
import io.micronaut.http.HttpResponse;
import io.micronaut.http.HttpStatus;
import io.micronaut.http.annotation.*;

import java.util.Optional;

@Controller("/api/products")
public class ProductController {

    private final ProductRepository productRepository;

    public ProductController(ProductRepository productRepository) {
        this.productRepository = productRepository;
    }

    @Get
    public Iterable<Product> getAll() {
        return productRepository.findAll();
    }

    @Get("/{id}")
    public HttpResponse<Product> getById(Long id) {
        return productRepository.findById(id)
                .map(HttpResponse::ok)
                .orElse(HttpResponse.notFound());
    }

    @Post
    @Status(HttpStatus.CREATED)
    public Product create(@Body Product product) {
        return productRepository.save(product);
    }

    @Put("/{id}")
    public HttpResponse<Product> update(Long id, @Body Product updatedProduct) {
        Optional<Product> existingOpt = productRepository.findById(id);
        if (existingOpt.isEmpty()) {
            return HttpResponse.notFound();
        }
        Product existing = existingOpt.get();
        existing.setName(updatedProduct.getName());
        existing.setDescription(updatedProduct.getDescription());
        existing.setPrice(updatedProduct.getPrice());
        return HttpResponse.ok(productRepository.update(existing));
    }

    @Delete("/{id}")
    public HttpResponse<?> delete(Long id) {
        if (!productRepository.existsById(id)) {
            return HttpResponse.notFound();
        }
        productRepository.deleteById(id);
        return HttpResponse.noContent();
    }
}

